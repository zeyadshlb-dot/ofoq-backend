package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
)

type StudentAuthController struct {
}

func NewStudentAuthController() *StudentAuthController {
	return &StudentAuthController{}
}

// Register handles student registration with dynamic validation
// @Summary Register student
// @Description Register a student with dynamic fields defined by the tenant's instructor
// @Tags Student Auth
// @Accept json
// @Produce json
// @Param tenant_slug formData string true "Tenant Slug"
// @Param stage_id formData int true "Educational Stage ID"
// @Param name formData string true "Full Name"
// @Param phone formData string true "Phone Number"
// @Param password formData string true "Password"
// @Param custom_data formData string false "JSON string of custom fields (e.g. {'parent_phone': '...'})"
// @Success 201 {object} models.Student
// @Failure 400 {object} map[string]interface{}
// @Router /student/register [post]
func (r *StudentAuthController) Register(ctx http.Context) http.Response {
	tenantSlug := ctx.Request().Input("tenant_slug")
	stageID := ctx.Request().InputInt("stage_id")
	name := ctx.Request().Input("name")
	phone := ctx.Request().Input("phone")
	password := ctx.Request().Input("password")
	customDataRaw := ctx.Request().Input("custom_data", "{}")

	if tenantSlug == "" || stageID == 0 || name == "" || phone == "" || password == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Missing basic fields"})
	}

	// 1. Get Tenant From Slug
	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", tenantSlug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid Tenant"})
	}

	// 2. Fetch Schema from Mongo
	if err := r.validateCustomFields(tenant.Slug, customDataRaw); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": err.Error()})
	}

	// 3. Create Student
	hashed, _ := facades.Hash().Make(password)
	student := models.Student{
		TenantID:           tenant.ID,
		EducationalStageID: uint(stageID),
		Name:               name,
		Phone:              phone,
		Password:           hashed,
		CustomData:         customDataRaw,
		Status:             "active",
	}

	if err := facades.Orm().Query().Create(&student); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": "Registration failed (Duplicate phone for this tenant?)"})
	}

	// ----------------------------------------------------
	// Trigger WhatsApp Welcome Automation
	// ----------------------------------------------------
	tenantDomain := tenant.CustomDomain
	if tenantDomain == "" {
		tenantDomain = tenant.Slug + ".ofoq.app"
	}

	queue := models.WhatsappQueue{
		TenantID: tenant.ID,
		Phone:    student.Phone,
		Message:  fmt.Sprintf("welcome_new_user|{\"studentName\":\"%s\", \"platformName\":\"%s\"}", student.Name, tenant.Name),
		Status:   "pending",
	}
	facades.Orm().Query().Create(&queue)

	return ctx.Response().Json(http.StatusCreated, student)
}

func (r *StudentAuthController) validateCustomFields(slug string, rawData string) error {
	if database.MongoClient == nil {
		return nil // Skip if mongo is down
	}

	dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	var layout models.TenantUiLayout
	err := database.MongoClient.Database(dbName).Collection("tenant_ui_layouts").FindOne(context.Background(), map[string]string{"tenant_slug": slug}).Decode(&layout)
	if err != nil {
		return nil // No custom layout defined
	}

	var providedData map[string]any
	json.Unmarshal([]byte(rawData), &providedData)

	for _, field := range layout.RegisterFields {
		isRequired, _ := field["required"].(bool)
		name, _ := field["name"].(string)
		label, _ := field["label"].(string)

		if isRequired && name != "" {
			val, exists := providedData[name]
			if !exists || fmt.Sprintf("%v", val) == "" {
				lbl := label
				if lbl == "" {
					lbl = name
				}
				return fmt.Errorf("field '%s' (%s) is required", name, lbl)
			}
		}
	}

	return nil
}

// Login handles student login
// @Summary Login student
// @Description Login with phone, password and device fingerprint (isolated by tenant_id)
// @Tags Student Auth
// @Accept json
// @Produce json
// @Param tenant_slug formData string true "Tenant Slug"
// @Param phone formData string true "Phone"
// @Param password formData string true "Password"
// @Param device_fingerprint formData string true "Device Unique Fingerprint"
// @Param device_name formData string true "Device Name (e.g. iPhone 13)"
// @Param device_type formData string false "Device Type (mobile, desktop, tablet)"
// @Success 200 {object} map[string]interface{}
// @Router /student/login [post]
func (r *StudentAuthController) Login(ctx http.Context) http.Response {
	tenantSlug := ctx.Request().Input("tenant_slug")
	phone := ctx.Request().Input("phone")
	password := ctx.Request().Input("password")
	fingerprint := ctx.Request().Input("device_fingerprint")
	deviceName := ctx.Request().Input("device_name")
	deviceType := ctx.Request().Input("device_type", "desktop")

	if fingerprint == "" || tenantSlug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Tenant slug and device fingerprint are required"})
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", tenantSlug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid Tenant"})
	}

	var student models.Student
	if err := facades.Orm().Query().Where("tenant_id = ? AND phone = ?", tenant.ID, phone).First(&student); err != nil || student.ID == 0 {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "رقم الهاتف أو كلمة المرور غير صحيحة"})
	}

	if student.Status == "suspended" {
		return ctx.Response().Json(http.StatusForbidden, map[string]any{"error": "هذا الحساب موقوف، الرجاء التواصل مع الإدارة"})
	}

	if !facades.Hash().Check(password, student.Password) {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "رقم الهاتف أو كلمة المرور غير صحيحة"})
	}

	// Device Security Check
	var device models.StudentDevice
	err := facades.Orm().Query().Where("student_id = ? AND device_fingerprint = ?", student.ID, fingerprint).First(&device)

	now := time.Now()
	if err != nil {
		// New Device: Check Limit
		devicesCount, _ := facades.Orm().Query().Model(&models.StudentDevice{}).Where("student_id = ?", student.ID).Count()

		maxDevices := tenant.MaxDevices
		if maxDevices <= 0 {
			maxDevices = 2 // Hardcoded fallback to 2
		}

		if devicesCount >= int64(maxDevices) {
			return ctx.Response().Json(http.StatusForbidden, map[string]any{
				"error": "لقد وصلت للحد الأقصى من الأجهزة المسموح بها لتسجيل الدخول (جهازين). قم بإزالة جهاز من حسابك أو تواصل مع الدعم.",
			})
		}

		// Register new device
		newDevice := models.StudentDevice{
			TenantID:          tenant.ID,
			StudentID:         student.ID,
			DeviceFingerprint: fingerprint,
			DeviceName:        deviceName,
			DeviceType:        deviceType,
			LastLoginAt:       &now,
		}
		facades.Orm().Query().Create(&newDevice)
	} else {
		// Existing Device: Update last login
		device.LastLoginAt = &now
		facades.Orm().Query().Save(&device)
	}

	token, err := facades.Auth(ctx).Guard("student").Login(&student)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": "Login failed"})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"token":   token,
		"student": student,
	})
}

// Me retrieves current student profile
// @Summary Student profile
// @Description Get authenticated student profile
// @Tags Student Auth
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} models.Student
// @Router /student/me [get]
func (r *StudentAuthController) Me(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Unauthorized"})
	}

	var enrollments []models.CourseEnrollment
	facades.Orm().Query().Where("student_id = ? AND status = ?", student.ID, "active").Find(&enrollments)
	
	var enrolledCourseIDs []uint
	for _, e := range enrollments {
		enrolledCourseIDs = append(enrolledCourseIDs, e.CourseID)
	}
	student.EnrolledCourseIDs = enrolledCourseIDs

	return ctx.Response().Json(http.StatusOK, student)
}
