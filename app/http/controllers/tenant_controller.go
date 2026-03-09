package controllers

import (
	"context"
	"encoding/json"
	"math"
	"strconv"

	"github.com/goravel/framework/contracts/http"
	"go.mongodb.org/mongo-driver/mongo/options"

	"goravel/app/database"
	"goravel/app/facades"
	rTenant "goravel/app/http/requests/tenant"
	"goravel/app/models"
	"goravel/app/scopes"
	"goravel/app/services/realtime"
	"goravel/app/services/tenant"
	"goravel/app/utils"
)

type TenantController struct {
	tenantService *tenant.TenantService
}

func NewTenantController() *TenantController {
	return &TenantController{
		tenantService: tenant.NewTenantService(),
	}
}

// Index lists instructor's tenants
// @Summary List tenants
// @Description Get all platforms owned by the authenticated instructor
// @Tags Tenant Management
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.ApiResponse{data=[]models.Tenant}
// @Router /tenants [get]
func (c *TenantController) Index(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "Unauthorized", nil)
	}

	var tenants []models.Tenant
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("instructor_id = ?", instructor.ID).Find(&tenants)

	return utils.Success(ctx, tenants, "تم جلب المنصات بنجاح")
}

// Store creates a new tenant
// @Summary Create tenant
// @Description Create a new sub-platform and initialize its UI layout and auth schema in MongoDB
// @Tags Tenant Management
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body rTenant.StoreRequest true "Tenant Creation Payload"
// @Success 201 {object} utils.ApiResponse{data=models.Tenant}
// @Router /tenants [post]
func (c *TenantController) Store(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "Unauthorized", nil)
	}

	// 1. Validate Form Request
	var req rTenant.StoreRequest
	validator, err := ctx.Request().ValidateRequest(&req)
	if err != nil {
		return utils.Error(ctx, http.StatusBadRequest, "Invalid request body", err.Error())
	}
	if validator != nil {
		return utils.Error(ctx, http.StatusUnprocessableEntity, "خطأ في التحقق من البيانات", validator.All())
	}

	// 2. Business Logic via Service
	pType := req.PlatformType
	if pType == "" {
		pType = "solo"
	}

	tenantData, err := c.tenantService.CreateTenant(instructor, req.Name, req.Slug, pType)
	if err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "تعذر إنشاء المنصة (قد يكون المعرف مستخدم مسبقاً)", err.Error())
	}

	// Send Real-time Dashboard Event
	go func() {
		event := realtime.DashboardEvent{
			Type:    "tenant_created",
			Message: "تم إنشاء منصة تعليمية جديدة بنجاح: " + req.Name,
			Data: map[string]interface{}{
				"tenant_id": tenantData.ID,
				"slug":      req.Slug,
			},
		}
		realtime.Hub.Broadcast(event)
	}()

	// 3. Standard Response
	return utils.Success(ctx, tenantData, "تم إنشاء المنصة بنجاح")
}

// GetLayout retrieves UI layout from Mongo
// @Summary Get UI Layout
// @Description Fetch dynamic layout data for a platform
// @Tags Tenant Management
// @Produce json
// @Param slug query string true "Tenant Slug"
// @Success 200 {object} utils.ApiResponse{data=models.TenantUiLayout}
// @Router /tenants/layout [get]
func (c *TenantController) GetLayout(ctx http.Context) http.Response {
	slug := ctx.Request().Query("slug")
	if slug == "" {
		return utils.Error(ctx, http.StatusBadRequest, "Slug is required", nil)
	}

	if database.MongoClient == nil {
		return utils.Error(ctx, http.StatusInternalServerError, "Mongo disconnected", nil)
	}

	dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	var layout models.TenantUiLayout
	err := database.MongoClient.Database(dbName).Collection("tenant_ui_layouts").FindOne(context.Background(), map[string]string{"tenant_slug": slug}).Decode(&layout)
	if err != nil {
		return utils.Error(ctx, http.StatusNotFound, "الواجهة غير موجودة للمنصة", nil)
	}

	return utils.Success(ctx, layout, "تم الجلب بنجاح")
}

// StoreLayout creates a new UI layout in Mongo
// @Summary Create UI Layout
// @Description Create a new dynamic layout for a platform
// @Tags Tenant Management
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param slug formData string true "Tenant Slug"
// @Param theme formData string false "Theme JSON object"
// @Param pages formData string false "Pages JSON array"
// @Success 201 {object} utils.ApiResponse{data=models.TenantUiLayout}
// @Router /tenants/layout [post]
func (c *TenantController) StoreLayout(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "Unauthorized", nil)
	}

	var payload map[string]any
	if err := ctx.Request().Bind(&payload); err != nil {
		return utils.Error(ctx, http.StatusBadRequest, "Invalid JSON body", err.Error())
	}

	slug, _ := payload["slug"].(string)
	if slug == "" {
		slug = ctx.Request().Input("slug")
	}
	if slug == "" {
		return utils.Error(ctx, http.StatusBadRequest, "Slug is required", nil)
	}

	if database.MongoClient == nil {
		return utils.Error(ctx, http.StatusInternalServerError, "Mongo disconnected", nil)
	}

	dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	col := database.MongoClient.Database(dbName).Collection("tenant_ui_layouts")

	// Check if layout already exists
	filter := map[string]string{"tenant_slug": slug}
	count, err := col.CountDocuments(context.Background(), filter)
	if err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "خطأ أثناء التحقق", err.Error())
	}
	if count > 0 {
		return utils.Error(ctx, http.StatusConflict, "الواجهة موجودة بالفعل لهذه المنصة، استخدم PUT للتعديل", nil)
	}

	theme, _ := payload["theme"].(map[string]any)
	if len(theme) == 0 {
		themeStr := ctx.Request().Input("theme")
		if themeStr != "" {
			json.Unmarshal([]byte(themeStr), &theme)
		} else {
			theme = map[string]any{"primary": "#007bff", "font": "Outfit"}
		}
	}

	pages := []models.Page{}
	if pagesData, ok := payload["pages"]; ok {
		pagesJSON, _ := json.Marshal(pagesData)
		json.Unmarshal(pagesJSON, &pages)
	}

	if len(pages) == 0 {
		pagesStr := ctx.Request().Input("pages")
		if pagesStr != "" {
			json.Unmarshal([]byte(pagesStr), &pages)
		} else {
			pages = []models.Page{{Name: "Home", Blocks: []models.Block{}}}
		}
	}

	registerFields := []map[string]any{}
	if rfData, ok := payload["register-fields"]; ok {
		rfJSON, _ := json.Marshal(rfData)
		json.Unmarshal(rfJSON, &registerFields)
	}

	layout := models.TenantUiLayout{
		TenantSlug:     slug,
		Theme:          theme,
		Pages:          pages,
		RegisterFields: registerFields,
	}

	_, err = col.InsertOne(context.Background(), layout)
	if err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء إنشاء الواجهة", err.Error())
	}

	// Re-fetch to get the _id
	var saved models.TenantUiLayout
	_ = col.FindOne(context.Background(), filter).Decode(&saved)

	return ctx.Response().Json(http.StatusCreated, map[string]any{
		"status":  true,
		"message": "تم إنشاء الواجهة بنجاح",
		"data":    saved,
	})
}

// UpdateLayout updates the UI layout in Mongo
// @Summary Update UI Layout
// @Description Update the dynamic layout data for a platform
// @Tags Tenant Management
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param slug formData string true "Tenant Slug"
// @Param theme formData string false "Theme JSON object"
// @Param pages formData string false "Pages JSON array"
// @Success 200 {object} utils.ApiResponse{data=models.TenantUiLayout}
// @Router /tenants/layout [put]
func (c *TenantController) UpdateLayout(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "Unauthorized", nil)
	}

	var payload map[string]any
	if err := ctx.Request().Bind(&payload); err != nil {
		return utils.Error(ctx, http.StatusBadRequest, "Invalid JSON body", err.Error())
	}

	slug, _ := payload["slug"].(string)
	if slug == "" {
		slug = ctx.Request().Input("slug")
	}
	if slug == "" {
		return utils.Error(ctx, http.StatusBadRequest, "Slug is required", nil)
	}

	if database.MongoClient == nil {
		return utils.Error(ctx, http.StatusInternalServerError, "Mongo disconnected", nil)
	}

	theme, _ := payload["theme"].(map[string]any)
	if len(theme) == 0 {
		themeStr := ctx.Request().Input("theme")
		if themeStr != "" {
			json.Unmarshal([]byte(themeStr), &theme)
		}
	}

	pages := []models.Page{}
	if pagesData, ok := payload["pages"]; ok {
		pagesJSON, _ := json.Marshal(pagesData)
		json.Unmarshal(pagesJSON, &pages)
	}

	if len(pages) == 0 {
		pagesStr := ctx.Request().Input("pages")
		if pagesStr != "" {
			json.Unmarshal([]byte(pagesStr), &pages)
		}
	}

	registerFields := []map[string]any{}
	if rfData, ok := payload["register-fields"]; ok {
		rfJSON, _ := json.Marshal(rfData)
		json.Unmarshal(rfJSON, &registerFields)
	}

	layout := models.TenantUiLayout{
		TenantSlug:     slug,
		Theme:          theme,
		Pages:          pages,
		RegisterFields: registerFields,
	}

	dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	filter := map[string]string{"tenant_slug": slug}
	opts := options.Replace().SetUpsert(true)

	_, err := database.MongoClient.Database(dbName).Collection("tenant_ui_layouts").ReplaceOne(
		context.Background(), filter, layout, opts,
	)
	if err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء حفظ الواجهة", err.Error())
	}

	// Re-fetch to get the _id
	var saved models.TenantUiLayout
	_ = database.MongoClient.Database(dbName).Collection("tenant_ui_layouts").FindOne(
		context.Background(), filter,
	).Decode(&saved)

	return utils.Success(ctx, saved, "تم تحديث الواجهة بنجاح")
}

// GetFinancialAgreement retrieves the financial settings for a tenant
// @Summary Get Financial Agreement
// @Description Fetch billing rules, storage limits and commission percentage for a platform
// @Tags Tenant Management
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id query int true "Tenant ID"
// @Success 200 {object} utils.ApiResponse{data=models.TenantFinancialAgreement}
// @Router /tenants/financial-agreement [get]
func (c *TenantController) GetFinancialAgreement(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	if tID == 0 {
		return utils.Error(ctx, http.StatusBadRequest, "Tenant ID is required", nil)
	}

	var agreement models.TenantFinancialAgreement
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID).First(&agreement); err != nil {
		return utils.Error(ctx, http.StatusNotFound, "الاتفاق المالي غير موجود", nil)
	}

	return utils.Success(ctx, agreement, "تم الجلب بنجاح")
}

// UpdateFinancialAgreement updates the financial settings for a tenant
// @Summary Update Financial Agreement
// @Description Update billing rules, storage limits and commission percentage for a platform
// @Tags Tenant Management
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id formData int true "Tenant ID"
// @Param free_storage_gb formData number false "Free storage in GB"
// @Param ofoq_commission_percentage formData number false "Commission %"
// @Param custom_gb_price formData number false "Custom price per extra GB"
// @Success 200 {object} utils.ApiResponse{data=models.TenantFinancialAgreement}
// @Router /tenants/financial-agreement [put]
func (c *TenantController) UpdateFinancialAgreement(ctx http.Context) http.Response {
	tID := ctx.Request().InputInt("tenant_id")
	if tID == 0 {
		return utils.Error(ctx, http.StatusBadRequest, "Tenant ID is required", nil)
	}

	var agreement models.TenantFinancialAgreement
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID).First(&agreement); err != nil {
		return utils.Error(ctx, http.StatusNotFound, "الاتفاق المالي غير موجود", nil)
	}

	if ctx.Request().Input("free_storage_gb") != "" {
		agreement.FreeStorageGb, _ = strconv.ParseFloat(ctx.Request().Input("free_storage_gb"), 64)
	}
	if ctx.Request().Input("ofoq_commission_percentage") != "" {
		agreement.OfoqCommissionPercentage, _ = strconv.ParseFloat(ctx.Request().Input("ofoq_commission_percentage"), 64)
	}
	if ctx.Request().Input("custom_gb_price") != "" {
		val, _ := strconv.ParseFloat(ctx.Request().Input("custom_gb_price"), 64)
		agreement.CustomGbPrice = &val
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Save(&agreement); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء الحفظ", err.Error())
	}

	return utils.Success(ctx, agreement, "تم تحديث الاتفاق المالي بنجاح")
}

// GetVideoWalletStats retrieves storage and financial stats for the video wallet
func (c *TenantController) GetVideoWalletStats(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "Unauthorized", nil)
	}

	tID := ctx.Request().QueryInt("tenant_id")
	slug := ctx.Request().Query("slug")

	if tID == 0 && slug != "" {
		var tenant models.Tenant
		facades.Orm().Query().Where("slug = ?", slug).First(&tenant)
		tID = int(tenant.ID)
	}

	if tID == 0 {
		var tenant models.Tenant
		facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant)
		tID = int(tenant.ID)
	}

	if tID == 0 {
		return utils.Error(ctx, http.StatusNotFound, "Tenant not found", nil)
	}

	var agreement models.TenantFinancialAgreement
	facades.Orm().Query().Where("tenant_id = ?", tID).First(&agreement)

	var usedBytes int64
	facades.Orm().Query().Table("tenant_videos").
		Where("tenant_id = ? AND status != ?", tID, "failed").
		Select("COALESCE(SUM(file_size_bytes), 0)").Scan(&usedBytes)

	usedGB := float64(usedBytes) / (1024 * 1024 * 1024)

	return utils.Success(ctx, map[string]any{
		"agreement":    agreement,
		"used_gb":      math.Round(usedGB*100) / 100,
		"total_gb":     agreement.FreeStorageGb,
		"available_gb": math.Max(0, math.Round((agreement.FreeStorageGb-usedGB)*100)/100),
	}, "تم جلب إحصائيات المحفظة")
}
// RechargeVideoWallet adds storage GBs to a tenant's wallet
func (c *TenantController) RechargeVideoWallet(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "غير مصرح لك", nil)
	}

	var payload map[string]any
	if err := ctx.Request().Bind(&payload); err != nil {
		return utils.Error(ctx, http.StatusBadRequest, "خطأ في قراءة البيانات", err.Error())
	}

	slug, _ := payload["slug"].(string)
	if slug == "" {
		return utils.Error(ctx, http.StatusBadRequest, "المعرف (slug) مطلوب", nil)
	}

	var gbAmount float64
	if val, ok := payload["gb"]; ok {
		switch v := val.(type) {
		case float64:
			gbAmount = v
		case string:
			gbAmount, _ = strconv.ParseFloat(v, 64)
		}
	}

	if gbAmount <= 0 {
		return utils.Error(ctx, http.StatusBadRequest, "كمية الجيجات (gb) غير صالحة", nil)
	}

	// 1. Find the tenant by slug
	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil {
		return utils.Error(ctx, http.StatusNotFound, "المنصة غير موجودة", nil)
	}

	// 2. Update the financial agreement
	var agreement models.TenantFinancialAgreement
	if err := facades.Orm().Query().Where("tenant_id = ?", tenant.ID).First(&agreement); err != nil {
		return utils.Error(ctx, http.StatusNotFound, "الاتفاق المالي غير موجود", nil)
	}

	agreement.FreeStorageGb += gbAmount

	if err := facades.Orm().Query().Save(&agreement); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء تحديث المساحة", err.Error())
	}

	return utils.Success(ctx, agreement, "تم شحن المساحة الإضافية بنجاح")
}
