package video

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"goravel/app/facades"
	"goravel/app/models"
)

// ─────────────────────────────────────────────────
// VIDEO PROCESSOR
// ─────────────────────────────────────────────────

type VideoProcessor struct {
	VideoID   string
	TenantID  uint
	InputPath string
	OutputDir string
}

func NewVideoProcessor(videoID string, tenantID uint, inputPath string) *VideoProcessor {
	outputDir := filepath.Join("storage", "app", "tmp", "videos", videoID)
	return &VideoProcessor{
		VideoID:   videoID,
		TenantID:  tenantID,
		InputPath: inputPath,
		OutputDir: outputDir,
	}
}

// Process runs the full pipeline: probe → transcode → upload → cleanup
func (p *VideoProcessor) Process() {
	p.updateStatus("processing", 0, "")

	// 1. Get video duration using ffprobe
	duration, err := p.getDuration()
	if err != nil {
		p.failWithError("ffprobe failed: " + err.Error())
		return
	}

	// Update duration in DB
	facades.Orm().Query().Model(&models.Video{}).
		Where("video_id = ?", p.VideoID).
		Update("duration_seconds", int(duration))

	// 2. Transcode to HLS
	if err := p.transcodeToHLS(duration); err != nil {
		p.failWithError("FFmpeg failed: " + err.Error())
		return
	}

	p.broadcastProgress("processing", 80)

	// 3. Upload to Backblaze B2
	videoURL, err := p.uploadToB2()
	if err != nil {
		p.failWithError("B2 upload failed: " + err.Error())
		return
	}

	p.broadcastProgress("processing", 95)

	// 4. Cleanup local files
	p.cleanup()

	// 5. Finalize
	p.updateStatusReady(videoURL)
	p.broadcastProgress("ready", 100)

	log.Printf("[VideoProcessor] ✅ Video %s processed successfully: %s", p.VideoID, videoURL)
}

// ─────────────────────────────────────────────────
// FFPROBE - Get Duration
// ─────────────────────────────────────────────────

func (p *VideoProcessor) getDuration() (float64, error) {
	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		p.InputPath,
	)

	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe error: %v", err)
	}

	durationStr := strings.TrimSpace(string(output))
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, fmt.Errorf("could not parse duration: %v", err)
	}

	return duration, nil
}

// ─────────────────────────────────────────────────
// FFMPEG - Transcode to HLS
// ─────────────────────────────────────────────────

func (p *VideoProcessor) transcodeToHLS(totalDuration float64) error {
	os.MkdirAll(p.OutputDir, 0755)

	outputFile := filepath.Join(p.OutputDir, "index.m3u8")

	cmd := exec.Command("ffmpeg",
		"-i", p.InputPath,
		"-vcodec", "libx264",
		"-crf", "23",
		"-preset", "veryfast",
		"-pix_fmt", "yuv420p",
		"-acodec", "aac",
		"-b:a", "128k",
		"-ar", "44100",
		"-profile:v", "baseline",
		"-level", "3.0",
		"-start_number", "0",
		"-hls_time", "10",
		"-hls_list_size", "0",
		"-hls_segment_filename", filepath.Join(p.OutputDir, "segment_%03d.ts"),
		"-f", "hls",
		"-y",                  // overwrite
		"-progress", "pipe:2", // force progress to stderr
		outputFile,
	)

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("could not get stderr pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start ffmpeg: %v", err)
	}

	// Parse FFmpeg progress from stderr
	timeRegex := regexp.MustCompile(`out_time_us=(\d+)`)
	scanner := bufio.NewScanner(stderrPipe)
	lastProgress := 0

	for scanner.Scan() {
		line := scanner.Text()

		matches := timeRegex.FindStringSubmatch(line)
		if len(matches) > 1 {
			timeUs, _ := strconv.ParseFloat(matches[1], 64)
			timeSec := timeUs / 1_000_000.0

			if totalDuration > 0 {
				progress := int((timeSec / totalDuration) * 75) // 0-75% for transcoding
				if progress > 75 {
					progress = 75
				}

				// Broadcast every 3% change
				if progress-lastProgress >= 3 {
					lastProgress = progress
					p.broadcastProgress("processing", progress)
					p.updateStatus("processing", progress, "")
				}
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg exited with error: %v", err)
	}

	return nil
}

// ─────────────────────────────────────────────────
// BACKBLAZE B2 UPLOAD (S3 Compatible)
// ─────────────────────────────────────────────────

func (p *VideoProcessor) uploadToB2() (string, error) {
	endpoint := strings.Trim(facades.Config().GetString("B2_ENDPOINT"), `"`)
	keyID := strings.Trim(facades.Config().GetString("B2_KEY_ID"), `"`)
	appKey := strings.Trim(facades.Config().GetString("B2_APPLICATION_KEY"), `"`)
	bucket := strings.Trim(facades.Config().GetString("B2_BUCKET"), `"`)
	region := strings.Trim(facades.Config().GetString("B2_REGION"), `"`)
	cfURL := strings.Trim(facades.Config().GetString("CLOUDFLARE_VIDEO_URL"), `"`)

	// Create S3 client for B2
	resolver := aws.EndpointResolverWithOptionsFunc(func(service, reg string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL: endpoint,
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(region),
		config.WithEndpointResolverWithOptions(resolver),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(keyID, appKey, "")),
	)
	if err != nil {
		return "", fmt.Errorf("could not load AWS config: %v", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	// Walk through output directory and upload all HLS files
	err = filepath.Walk(p.OutputDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}

		// Only upload HLS files
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".m3u8" && ext != ".ts" {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("could not open file %s: %v", path, err)
		}
		defer file.Close()

		// S3 key: videos/{video_id}/{filename}
		key := fmt.Sprintf("videos/%s/%s", p.VideoID, info.Name())

		contentType := "video/MP2T"
		if ext == ".m3u8" {
			contentType = "application/vnd.apple.mpegurl"
		}

		_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
			Bucket:      aws.String(bucket),
			Key:         aws.String(key),
			Body:        file,
			ContentType: aws.String(contentType),
		})
		if err != nil {
			return fmt.Errorf("could not upload %s: %v", key, err)
		}

		log.Printf("[B2 Upload] ✅ Uploaded: %s", key)
		return nil
	})

	if err != nil {
		return "", err
	}

	// Build the final Cloudflare URL
	videoURL := fmt.Sprintf("%s/videos/%s/index.m3u8", cfURL, p.VideoID)
	return videoURL, nil
}

// ─────────────────────────────────────────────────
// HELPERS
// ─────────────────────────────────────────────────

func (p *VideoProcessor) cleanup() {
	os.RemoveAll(p.OutputDir)
	log.Printf("[VideoProcessor] 🧹 Cleaned up local files for %s", p.VideoID)
}

func (p *VideoProcessor) updateStatus(status string, progress int, errMsg string) {
	updates := map[string]any{
		"status":   status,
		"progress": progress,
	}
	if errMsg != "" {
		updates["error_message"] = errMsg
	}

	facades.Orm().Query().Model(&models.Video{}).
		Where("video_id = ?", p.VideoID).
		Update(updates)
}

func (p *VideoProcessor) updateStatusReady(videoURL string) {
	facades.Orm().Query().Model(&models.Video{}).
		Where("video_id = ?", p.VideoID).
		Update(map[string]any{
			"status":    "ready",
			"progress":  100,
			"video_url": videoURL,
		})
}

func (p *VideoProcessor) failWithError(errMsg string) {
	log.Printf("[VideoProcessor] ❌ Error for %s: %s", p.VideoID, errMsg)
	p.updateStatus("failed", 0, errMsg)
	p.broadcastProgress("failed", 0)
	Hub.Broadcast(VideoEvent{
		VideoID: p.VideoID,
		Status:  "failed",
		Error:   errMsg,
	})
	p.cleanup()
}

func (p *VideoProcessor) broadcastProgress(status string, progress int) {
	Hub.Broadcast(VideoEvent{
		VideoID:  p.VideoID,
		Status:   status,
		Progress: progress,
	})
}
