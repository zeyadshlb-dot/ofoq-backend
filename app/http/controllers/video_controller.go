package controllers

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	gohttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
	videoservice "goravel/app/services/video"
)

type VideoController struct{}

func NewVideoController() *VideoController {
	return &VideoController{}
}

// resolveTenantID resolves tenant from tenant_id or slug
func (r *VideoController) resolveTenantID(ctx gohttp.Context) int {
	tID := ctx.Request().InputInt("tenant_id")
	if tID == 0 {
		tID = ctx.Request().QueryInt("tenant_id")
	}
	slug := ctx.Request().Input("slug")
	if slug == "" {
		slug = ctx.Request().Query("slug")
	}

	if tID == 0 && slug != "" {
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err == nil && tenant.ID != 0 {
			tID = int(tenant.ID)
		}
	}
	return tID
}

// Upload handles video file upload and dispatches processing
func (r *VideoController) Upload(ctx gohttp.Context) gohttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(gohttp.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	tID := r.resolveTenantID(ctx)
	if tID == 0 {
		return ctx.Response().Json(gohttp.StatusBadRequest, map[string]any{"error": "tenant_id or slug is required"})
	}

	// 1. Check storage quota
	var agreement models.TenantFinancialAgreement
	facades.Orm().Query().Where("tenant_id = ?", tID).First(&agreement)

	var usedBytes int64
	facades.Orm().Query().Table("tenant_videos").
		Where("tenant_id = ? AND status != ?", tID, "failed").
		Select("COALESCE(SUM(file_size_bytes), 0)").Scan(&usedBytes)

	// Get uploaded file header first to check size
	_, header, err := ctx.Request().Origin().FormFile("video")
	if err != nil {
		return ctx.Response().Json(gohttp.StatusBadRequest, map[string]any{"error": "video file is required"})
	}

	limitBytes := int64(agreement.FreeStorageGb * 1024 * 1024 * 1024)
	if limitBytes > 0 && usedBytes+header.Size > limitBytes {
		return ctx.Response().Json(gohttp.StatusForbidden, map[string]any{
			"error":    "عذراً، لقد استهلكت كامل المساحة التخزينية المتاحة (5 جيجا). يرجى التواصل مع الإدارة لزيادة المساحة.",
			"used_gb":  usedBytes / (1024 * 1024 * 1024),
			"total_gb": agreement.FreeStorageGb,
		})
	}

	// Re-open file for processing
	file, _, _ := ctx.Request().Origin().FormFile("video")
	defer file.Close()

	// Generate unique video ID
	videoID := uuid.New().String()

	// Create local tmp directory
	tmpDir := filepath.Join("storage", "app", "tmp", "videos", videoID)
	os.MkdirAll(tmpDir, 0755)

	// Save to local storage
	localPath := filepath.Join(tmpDir, "original.mp4")
	out, err := os.Create(localPath)
	if err != nil {
		return ctx.Response().Json(gohttp.StatusInternalServerError, map[string]any{"error": "Could not save video file"})
	}
	defer out.Close()

	written, err := io.Copy(out, file)
	if err != nil {
		return ctx.Response().Json(gohttp.StatusInternalServerError, map[string]any{"error": "Could not write video file"})
	}

	// Create DB record
	var lessonID *uint
	if lid := ctx.Request().InputInt("lesson_id"); lid > 0 {
		l := uint(lid)
		lessonID = &l
	}

	video := models.Video{
		TenantID:      uint(tID),
		VideoID:       videoID,
		OriginalName:  header.Filename,
		Status:        "pending",
		Progress:      0,
		FileSizeBytes: written,
		LessonID:      lessonID,
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&video); err != nil {
		return ctx.Response().Json(gohttp.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	// Dispatch background processing (goroutine)
	go func() {
		processor := videoservice.NewVideoProcessor(videoID, uint(tID), localPath)
		processor.Process()
	}()

	return ctx.Response().Json(gohttp.StatusOK, map[string]any{
		"message":    "Video upload started",
		"video_id":   videoID,
		"status":     "pending",
		"status_url": fmt.Sprintf("/api/v1/videos/%s/status", videoID),
	})
}

// GetStatus returns the current status of a video (polling endpoint)
func (r *VideoController) GetStatus(ctx gohttp.Context) gohttp.Response {
	videoID := ctx.Request().Route("video_id")
	if videoID == "" {
		return ctx.Response().Json(gohttp.StatusBadRequest, map[string]any{"error": "video_id is required"})
	}

	var video models.Video
	if err := facades.Orm().Query().Where("video_id = ?", videoID).First(&video); err != nil {
		return ctx.Response().Json(gohttp.StatusNotFound, map[string]any{"error": "Video not found"})
	}

	return ctx.Response().Json(gohttp.StatusOK, map[string]any{
		"video_id":         video.VideoID,
		"status":           video.Status,
		"progress":         video.Progress,
		"original_name":    video.OriginalName,
		"duration_seconds": video.DurationSeconds,
		"file_size_bytes":  video.FileSizeBytes,
		"video_url":        video.VideoURL,
		"error_message":    video.ErrorMessage,
		"created_at":       video.CreatedAt,
	})
}

// IndexVideos lists videos for a tenant
func (r *VideoController) IndexVideos(ctx gohttp.Context) gohttp.Response {
	tID := r.resolveTenantID(ctx)
	if tID == 0 {
		return ctx.Response().Json(gohttp.StatusBadRequest, map[string]any{"error": "tenant_id or slug is required"})
	}

	var videos []models.Video
	facades.Orm().Query().Where("tenant_id = ?", tID).Order("created_at desc").Find(&videos)

	return ctx.Response().Json(gohttp.StatusOK, videos)
}

// DestroyVideo deletes a video record
func (r *VideoController) DestroyVideo(ctx gohttp.Context) gohttp.Response {
	videoID := ctx.Request().Route("video_id")
	var video models.Video
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("video_id = ?", videoID).Delete(&video)
	return ctx.Response().Json(gohttp.StatusOK, map[string]any{"message": "Video deleted"})
}
