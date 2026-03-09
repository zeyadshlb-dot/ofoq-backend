package controllers

import (
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
)

type StudentController struct {
}

func NewStudentController() *StudentController {
	return &StudentController{}
}

// Index lists students for a tenant/stage
// @Summary List students
// @Description Get students for a specific platform and optionally filter by stage
// @Tags Student Management
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id query int true "Tenant ID"
// @Param stage_id query int false "Optional Stage ID"
// @Success 200 {array} models.Student
// @Router /students [get]
func (r *StudentController) Index(ctx http.Context) http.Response {
	// Guard: Instructor only
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	slug := ctx.Request().Query("slug")
	stageID := ctx.Request().QueryInt("stage_id")

	if slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Tenant slug is required"})
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	query := facades.Orm().Query().Where("tenant_id = ?", tenant.ID)
	if stageID != 0 {
		query = query.Where("educational_stage_id = ?", stageID)
	}

	var students []models.Student
	query.Find(&students)

	return ctx.Response().Json(http.StatusOK, students)
}

// Update updates student status or info
// @Summary Update student
// @Description Instructor updates student status (active/suspended) or basic info
// @Tags Student Management
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Student ID"
// @Param name formData string false "Name"
// @Param status formData string false "active or suspended"
// @Success 200 {object} models.Student
// @Router /students/{id} [put]
func (r *StudentController) Update(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	slug := ctx.Request().Input("slug")
	if slug == "" {
		slug = ctx.Request().Query("slug")
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var student models.Student
	if err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", id, tenant.ID).First(&student); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Student not found"})
	}

	if ctx.Request().Input("name") != "" {
		student.Name = ctx.Request().Input("name")
	}
	if ctx.Request().Input("status") != "" {
		student.Status = ctx.Request().Input("status")
	}

	facades.Orm().Query().Save(&student)
	return ctx.Response().Json(http.StatusOK, student)
}

// Destroy deletes a student record
// @Summary Delete student
// @Description Remove a student (Soft delete)
// @Tags Student Management
// @Security ApiKeyAuth
// @Param id path int true "Student ID"
// @Success 200 {object} map[string]interface{}
// @Router /students/{id} [delete]
func (r *StudentController) Destroy(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	slug := ctx.Request().Input("slug")
	if slug == "" {
		slug = ctx.Request().Query("slug")
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var student models.Student
	res, err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", id, tenant.ID).Delete(&student)
	if err != nil || res.RowsAffected == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Student not found or delete failed"})
	}
	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Student deleted"})
}

// ListDevices lists registered devices for a student
// @Summary List student devices
// @Description Instructor views all devices registered for a specific student
// @Tags Student Management
// @Produce json
// @Security ApiKeyAuth
// @Param student_id query int true "Student ID"
// @Success 200 {array} models.StudentDevice
// @Router /students/devices [get]
func (r *StudentController) ListDevices(ctx http.Context) http.Response {
	sID := ctx.Request().QueryInt("student_id")
	slug := ctx.Request().Query("slug")

	if sID == 0 || slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Student ID and slug are required"})
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var devices []models.StudentDevice
	facades.Orm().Query().Where("student_id = ? AND tenant_id = ?", sID, tenant.ID).Find(&devices)

	return ctx.Response().Json(http.StatusOK, devices)
}

// DeleteDevice unregisters a device for a student
// @Summary Delete student device
// @Description Instructor removes a device fingerprint to allow the student to login from a new device
// @Tags Student Management
// @Security ApiKeyAuth
// @Param id path int true "Device Record ID"
// @Success 200 {object} map[string]interface{}
// @Router /students/devices/{id} [delete]
func (r *StudentController) DeleteDevice(ctx http.Context) http.Response {
	dID := ctx.Request().RouteInt("id")
	slug := ctx.Request().Input("slug")
	if slug == "" {
		slug = ctx.Request().Query("slug")
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var device models.StudentDevice
	res, err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", dID, tenant.ID).Delete(&device)
	if err != nil || res.RowsAffected == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Device not found or delete failed"})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Device removed successfully"})
}

// GetProgress retrieves lesson progress for a specific student
// @Summary Get student progress
// @Description Instructor views the video watch progress for a specific student
// @Tags Student Management
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Student ID"
// @Success 200 {array} models.LessonProgress
// @Router /students/{id}/progress [get]
func (r *StudentController) GetProgress(ctx http.Context) http.Response {
	sID := ctx.Request().RouteInt("id")
	slug := ctx.Request().Query("slug")

	if slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Tenant slug is required"})
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	// Verify the student belongs to the tenant
	var student models.Student
	if err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", sID, tenant.ID).First(&student); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Student not found"})
	}

	var progress []models.LessonProgress
	facades.Orm().Query().Where("student_id = ?", student.ID).Find(&progress)

	return ctx.Response().Json(http.StatusOK, progress)
}

// Leaderboard returns the top students by points for the platform
func (r *StudentController) Leaderboard(ctx http.Context) http.Response {
	slug := ctx.Request().Query("slug")
	if slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Tenant slug is required"})
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var students []models.Student
	// Top 20 students sorted by points descending
	if err := facades.Orm().Query().Where("tenant_id = ? AND points > 0", tenant.ID).Order("points desc").Limit(20).Find(&students); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": "Failed to fetch leaderboard"})
	}

	// Just return necessary data to keep payload clean
	var result []map[string]any
	for _, s := range students {
		result = append(result, map[string]any{
			"id":     s.ID,
			"name":   s.Name,
			"points": s.Points,
		})
	}

	return ctx.Response().Json(http.StatusOK, result)
}
