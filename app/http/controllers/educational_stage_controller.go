package controllers

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

type EducationalStageController struct {
}

func NewEducationalStageController() *EducationalStageController {
	return &EducationalStageController{}
}

// Index lists stages for a tenant
// @Summary List educational stages
// @Description Get all educational stages for a specific platform, ordered by order_index
// @Tags Educational Stages
// @Produce json
// @Param tenant_id query int false "Tenant ID"
// @Param slug query string false "Tenant Slug"
// @Success 200 {array} map[string]interface{}
// @Router /stages [get]
func (r *EducationalStageController) Index(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	slug := ctx.Request().Query("slug")

	if tID == 0 && slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Tenant ID or Slug is required"})
	}

	if tID == 0 && slug != "" {
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
			return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
		}
		tID = int(tenant.ID)
	}

	var stages []models.EducationalStage
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID).Order("order_index asc").Find(&stages)

	appURL := facades.Config().GetString("app.url")
	var result []map[string]any
	for _, s := range stages {
		result = append(result, map[string]any{
			"id":                s.ID,
			"tenant_id":         s.TenantID,
			"name":              s.Name,
			"short_description": s.ShortDescription,
			"image_path":        s.ImagePath,
			"full_image_url":    fmt.Sprintf("%s/storage/%s", appURL, s.ImagePath),
			"order_index":       s.OrderIndex,
			"status":            s.Status,
			"created_at":        s.CreatedAt,
		})
	}

	return ctx.Response().Json(http.StatusOK, result)
}

// Store creates a new stage with image processing
// @Summary Create educational stage
// @Description Create a new stage, process uploaded image (Resize 600px, Convert to WebP 80% quality)
// @Tags Educational Stages
// @Accept multipart/form-data
// @Produce json
// @Security ApiKeyAuth
// @Param slug formData string true "Tenant Slug"
// @Param name formData string true "Stage Name"
// @Param short_description formData string false "Description"
// @Param image formData file true "Image File (jpg, png, webp)"
// @Param order_index formData int false "Display Order"
// @Success 201 {object} models.EducationalStage
// @Router /stages [post]
func (r *EducationalStageController) Store(ctx http.Context) http.Response {
	// Guard: Instructor only
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	name := ctx.Request().Input("name")
	slug := ctx.Request().Input("slug")
	shortDesc := ctx.Request().Input("short_description")
	orderIndex := ctx.Request().InputInt("order_index", 0)

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}
	tID := int(tenant.ID)

	// 1. Process & Save Image
	processedPath, err := r.processImage(ctx)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": "Image processing failed: " + err.Error()})
	}

	// 2. Save to DB
	stage := models.EducationalStage{
		TenantID:         uint(tID),
		Name:             name,
		ShortDescription: shortDesc,
		ImagePath:        processedPath,
		OrderIndex:       orderIndex,
		Status:           "active",
	}

	if err := facades.Orm().Query().Create(&stage); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	appURL := facades.Config().GetString("app.url")
	return ctx.Response().Json(http.StatusCreated, map[string]any{
		"id":                stage.ID,
		"tenant_id":         stage.TenantID,
		"name":              stage.Name,
		"short_description": stage.ShortDescription,
		"image_path":        stage.ImagePath,
		"full_image_url":    fmt.Sprintf("%s/storage/%s", appURL, stage.ImagePath),
		"order_index":       stage.OrderIndex,
		"status":            stage.Status,
		"created_at":        stage.CreatedAt,
	})
}

func (r *EducationalStageController) processImage(ctx http.Context) (string, error) {
	file, _, err := ctx.Request().Origin().FormFile("image")
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Decode image
	img, err := imaging.Decode(file)
	if err != nil {
		return "", fmt.Errorf("could not decode image: %v", err)
	}

	// 2. Resize: Scale Down if width > 600px
	if img.Bounds().Dx() > 600 {
		img = imaging.Resize(img, 600, 0, imaging.Lanczos)
	}

	// 3. Prepare unique filename
	fileName := fmt.Sprintf("stage_%d.webp", time.Now().UnixNano())
	relDir := "stages"

	// Ensure directory exists
	facades.Storage().MakeDirectory(relDir)

	// Relative path for DB
	relPath := filepath.Join(relDir, fileName)
	// Absolute path for saving
	absPath := filepath.Join("public/storage", relPath)

	// 4. Save as WebP with 80% quality
	out, err := os.Create(absPath)
	if err != nil {
		return "", fmt.Errorf("could not create file: %v", err)
	}
	defer out.Close()

	err = webp.Encode(out, img, &webp.Options{Lossless: false, Quality: 80})
	if err != nil {
		return "", fmt.Errorf("could not encode webp: %v", err)
	}

	return relPath, nil
}

// Update updates stage details Pachinko!
// @Summary Update educational stage
// @Description Update stage details and optionally re-process a new image
// @Tags Educational Stages
// @Accept multipart/form-data
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Stage ID"
// @Param name formData string false "Stage Name"
// @Param short_description formData string false "Description"
// @Param image formData file false "New Image File"
// @Param order_index formData int false "Display Order"
// @Param status formData string false "active or hidden"
// @Success 200 {object} models.EducationalStage
// @Router /stages/{id} [put]
func (r *EducationalStageController) Update(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	slug := ctx.Request().Input("slug")
	if slug == "" {
		slug = ctx.Request().Query("slug")
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var stage models.EducationalStage
	if err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", id, tenant.ID).First(&stage); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Stage not found"})
	}

	if ctx.Request().Input("name") != "" {
		stage.Name = ctx.Request().Input("name")
	}
	if ctx.Request().Input("short_description") != "" {
		stage.ShortDescription = ctx.Request().Input("short_description")
	}
	if ctx.Request().Input("order_index") != "" {
		stage.OrderIndex = ctx.Request().InputInt("order_index")
	}
	if ctx.Request().Input("status") != "" {
		stage.Status = ctx.Request().Input("status")
	}

	// Optional new image
	if file, err := ctx.Request().File("image"); err == nil && file != nil {
		processedPath, err := r.processImage(ctx)
		if err == nil {
			stage.ImagePath = processedPath
		}
	}

	facades.Orm().Query().Save(&stage)
	appURL := facades.Config().GetString("app.url")
	return ctx.Response().Json(http.StatusOK, map[string]any{
		"id":                stage.ID,
		"tenant_id":         stage.TenantID,
		"name":              stage.Name,
		"short_description": stage.ShortDescription,
		"image_path":        stage.ImagePath,
		"full_image_url":    fmt.Sprintf("%s/storage/%s", appURL, stage.ImagePath),
		"order_index":       stage.OrderIndex,
		"status":            stage.Status,
		"created_at":        stage.CreatedAt,
	})
}

// Destroy deletes a stage Pachinko!
// @Summary Delete educational stage
// @Description Remove a stage (Soft delete)
// @Tags Educational Stages
// @Security ApiKeyAuth
// @Param id path int true "Stage ID"
// @Success 200 {object} map[string]interface{}
// @Router /stages/{id} [delete]
func (r *EducationalStageController) Destroy(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	slug := ctx.Request().Input("slug")
	if slug == "" {
		slug = ctx.Request().Query("slug")
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var stage models.EducationalStage
	res, err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", id, tenant.ID).Delete(&stage)
	if err != nil || res.RowsAffected == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Stage not found or delete failed"})
	}
	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Stage deleted"})
}
