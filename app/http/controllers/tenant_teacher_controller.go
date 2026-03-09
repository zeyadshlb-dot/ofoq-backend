package controllers

import (
	"strconv"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

type TenantTeacherController struct {
}

func NewTenantTeacherController() *TenantTeacherController {
	return &TenantTeacherController{}
}

// Login handles sub-teacher login
// @Summary Login teacher
// @Description Authenticate a teacher working in a specific academy/tenant
// @Tags Teacher Management
// @Accept json
// @Produce json
// @Param phone formData string true "Phone"
// @Param password formData string true "Password"
// @Success 200 {object} map[string]interface{}
// @Router /teacher/login [post]
func (r *TenantTeacherController) Login(ctx http.Context) http.Response {
	phone := ctx.Request().Input("phone")
	password := ctx.Request().Input("password")

	var teacher models.TenantTeacher
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("phone = ?", phone).First(&teacher); err != nil || teacher.ID == 0 {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Invalid credentials"})
	}

	if !facades.Hash().Check(password, teacher.Password) {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Invalid credentials"})
	}

	token, err := facades.Auth(ctx).Guard("tenant_teacher").Login(&teacher)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": "Auth failed"})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"token":   token,
		"teacher": teacher,
	})
}

// Store adds a teacher to a tenant
// @Summary Add teacher
// @Description Instructor adds a new teacher to one of their platforms
// @Tags Teacher Management
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id formData int true "Tenant ID"
// @Param name formData string true "Teacher Name"
// @Param phone formData string true "Phone"
// @Param password formData string true "Password"
// @Param share formData number true "Revenue Share %"
// @Success 201 {object} models.TenantTeacher
// @Router /teachers [post]
func (r *TenantTeacherController) Store(ctx http.Context) http.Response {
	// Only instructors can add teachers? (Simplified)
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	tenantID := ctx.Request().InputInt("tenant_id")
	name := ctx.Request().Input("name")
	phone := ctx.Request().Input("phone")
	password := ctx.Request().Input("password")
	shareStr := ctx.Request().Input("share")
	share, _ := strconv.ParseFloat(shareStr, 64)

	hashed, _ := facades.Hash().Make(password)

	teacher := models.TenantTeacher{
		TenantID:               uint(tenantID),
		Name:                   name,
		Phone:                  phone,
		Password:               hashed,
		RevenueSharePercentage: share,
		Status:                 "active",
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&teacher); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusCreated, teacher)
}

// Index lists teachers for a tenant
// @Summary List teachers
// @Description Get all teachers working in a specific platform
// @Tags Teacher Management
// @Produce json
// @Param tenant_id query int true "Tenant ID"
// @Success 200 {array} models.TenantTeacher
// @Router /teachers [get]
func (r *TenantTeacherController) Index(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	var teachers []models.TenantTeacher
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID).Find(&teachers)
	return ctx.Response().Json(http.StatusOK, teachers)
}
