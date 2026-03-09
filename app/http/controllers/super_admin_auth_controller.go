package controllers

import (
	"time"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
)

type SuperAdminAuthController struct {
}

func NewSuperAdminAuthController() *SuperAdminAuthController {
	return &SuperAdminAuthController{}
}

// Login handles administrative login
// @Summary Login admin
// @Description Authenticate admin with phone and password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param phone formData string true "Phone number"
// @Param password formData string true "Password"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/login [post]
func (r *SuperAdminAuthController) Login(ctx http.Context) http.Response {
	phone := ctx.Request().Input("phone")
	password := ctx.Request().Input("password")

	var admin models.SuperAdmin
	if err := facades.Orm().Query().Where("phone = ?", phone).First(&admin); err != nil || admin.ID == 0 {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{
			"error": "Invalid phone or password",
		})
	}

	if !facades.Hash().Check(password, admin.Password) {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{
			"error": "Invalid phone or password",
		})
	}

	now := time.Now()
	admin.LastLoginAt = &now
	facades.Orm().Query().Save(&admin)

	// Using facades.Auth(ctx).Login for simplicity
	// A proper custom guard might be needed in config/auth.go for SuperAdmin model
	token, err := facades.Auth(ctx).Guard("super_admin").Login(&admin)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{
			"error": "Failed to generate token",
		})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"token": token,
		"admin": admin,
	})
}

// Register handles administrative registration
// @Summary Register admin
// @Description Create a new super admin user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param phone formData string true "Phone number"
// @Param password formData string true "Password"
// @Param name formData string true "Full Name"
// @Success 201 {object} models.SuperAdmin
// @Failure 400 {object} map[string]interface{}
// @Router /auth/register [post]
func (r *SuperAdminAuthController) Register(ctx http.Context) http.Response {
	phone := ctx.Request().Input("phone")
	password := ctx.Request().Input("password")
	name := ctx.Request().Input("name")

	if phone == "" || password == "" || name == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error": "Missing required fields",
		})
	}

	hashedPassword, _ := facades.Hash().Make(password)

	admin := models.SuperAdmin{
		Phone:    phone,
		Name:     name,
		Password: hashedPassword,
		Role:     "super_admin",
	}

	if err := facades.Orm().Query().Create(&admin); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{
			"error": "Could not create super admin",
		})
	}

	return ctx.Response().Json(http.StatusCreated, admin)
}

// Me retrieves the current authenticated admin
// @Summary Get profile
// @Description Get personal profile of the logged-in admin
// @Tags Authentication
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} models.SuperAdmin
// @Failure 401 {object} map[string]interface{}
// @Router /auth/me [get]
func (r *SuperAdminAuthController) Me(ctx http.Context) http.Response {
	var admin models.SuperAdmin
	if err := facades.Auth(ctx).Guard("super_admin").User(&admin); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{
			"error": "Not authenticated",
		})
	}

	return ctx.Response().Json(http.StatusOK, admin)
}
