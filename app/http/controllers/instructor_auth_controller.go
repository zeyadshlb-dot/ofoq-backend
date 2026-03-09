package controllers

import (
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
)

type InstructorAuthController struct {
}

func NewInstructorAuthController() *InstructorAuthController {
	return &InstructorAuthController{}
}

// Login handles instructor login
// @Summary Login instructor
// @Description Authenticate instructor with phone and password
// @Tags Instructor Auth
// @Accept json
// @Produce json
// @Param phone formData string true "Phone number"
// @Param password formData string true "Password"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /instructor/login [post]
func (r *InstructorAuthController) Login(ctx http.Context) http.Response {
	phone := ctx.Request().Input("phone")
	password := ctx.Request().Input("password")

	var instructor models.Instructor
	if err := facades.Orm().Query().Where("phone = ?", phone).First(&instructor); err != nil || instructor.ID == 0 {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{
			"error": "Invalid phone or password",
		})
	}

	if !facades.Hash().Check(password, instructor.Password) {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{
			"error": "Invalid phone or password",
		})
	}

	// Use instructor guard
	token, err := facades.Auth(ctx).Guard("instructor").Login(&instructor)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{
			"error": "Failed to generate token",
		})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"token":      token,
		"instructor": instructor,
	})
}

// Register handles instructor registration
// @Summary Register instructor
// @Description Create a new instructor account
// @Tags Instructor Auth
// @Accept json
// @Produce json
// @Param phone formData string true "Phone number"
// @Param password formData string true "Password"
// @Param name formData string true "Full Name"
// @Param email formData string true "Email Address"
// @Param national_id formData string true "National ID"
// @Success 201 {object} models.Instructor
// @Failure 400 {object} map[string]interface{}
// @Router /instructor/register [post]
func (r *InstructorAuthController) Register(ctx http.Context) http.Response {
	phone := ctx.Request().Input("phone")
	password := ctx.Request().Input("password")
	name := ctx.Request().Input("name")
	email := ctx.Request().Input("email")
	nationalID := ctx.Request().Input("national_id")

	// التأكد من استلام جميع الحقول المطلوبة
	if phone == "" || password == "" || name == "" || nationalID == "" || email == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error": "Missing required fields",
		})
	}

	hashedPassword, _ := facades.Hash().Make(password)

	instructor := models.Instructor{
		Phone:            phone,
		Name:             name,
		Email:            email,
		Password:         hashedPassword,
		NationalID:       nationalID,
		Status:           "active",
		Bio:              "",         
		WithdrawalMethod: "{}", // الحل الجذري لتخطي مشكلة الـ JSON Invalid text في قاعدة البيانات
	}

	// حاول الحفظ، واطبع الخطأ الحقيقي لو فيه
	if err := facades.Orm().Query().Create(&instructor); err != nil {
		facades.Log().Error("Instructor Creation Database Error: " + err.Error())
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{
			"error": "Could not create instructor: " + err.Error(),
		})
	}

	// Create wallet automatically
	wallet := models.InstructorWallet{
		InstructorID: instructor.ID,
		Balance:      0,
	}
	facades.Orm().Query().Create(&wallet)

	return ctx.Response().Json(http.StatusCreated, instructor)
}

// Me retrieves current instructor
// @Summary Get instructor profile
// @Description Get profile of authenticated instructor
// @Tags Instructor Auth
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} models.Instructor
// @Router /instructor/me [get]
func (r *InstructorAuthController) Me(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{
			"error": "Not authenticated",
		})
	}

	return ctx.Response().Json(http.StatusOK, instructor)
}

