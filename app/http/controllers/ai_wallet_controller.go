package controllers

import (
	"fmt"
	"strconv"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
	aiService "goravel/app/services/ai"
	"goravel/app/services/realtime"
	"goravel/app/utils"
)

type AiWalletController struct {
	walletService *aiService.AiWalletService
}

func NewAiWalletController() *AiWalletController {
	return &AiWalletController{
		walletService: aiService.NewAiWalletService(),
	}
}

// resolveTenantID resolves tenant from tenant_id or slug or instructor session
func (r *AiWalletController) resolveTenantID(ctx http.Context) int {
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

	if tID == 0 {
		var instructor models.Instructor
		if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err == nil && instructor.ID != 0 {
			var tenant models.Tenant
			facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant)
			tID = int(tenant.ID)
		}
	}

	return tID
}

// ─────────────────────────────────────────────
// ADMIN APIs (Super Admin) — إدارة باقات النقاط
// ─────────────────────────────────────────────

// IndexPackages يعرض جميع باقات النقاط
// @Summary List AI Point Packages
// @Description Get all AI point packages (admin view includes inactive)
// @Tags AI Wallet (Admin)
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.ApiResponse{data=[]models.AiPointPackage}
// @Router /ai/packages [get]
func (c *AiWalletController) IndexPackages(ctx http.Context) http.Response {
	var packages []models.AiPointPackage
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Order("id asc").Find(&packages)
	return utils.Success(ctx, packages, "تم جلب الباقات بنجاح")
}

// StorePackage يضيف باقة نقاط جديدة
// @Summary Create AI Point Package
// @Description Add a new AI point package for purchase
// @Tags AI Wallet (Admin)
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param name formData string true "Package Name"
// @Param points_count formData int true "Number of Points"
// @Param price_in_qirsh formData int true "Price in Qirsh"
// @Param is_active formData bool false "Active status (default true)"
// @Success 201 {object} utils.ApiResponse{data=models.AiPointPackage}
// @Router /ai/packages [post]
func (c *AiWalletController) StorePackage(ctx http.Context) http.Response {
	name := ctx.Request().Input("name")
	pointsCount := ctx.Request().InputInt("points_count")
	priceInQirsh := ctx.Request().InputInt("price_in_qirsh")

	if name == "" || pointsCount <= 0 || priceInQirsh <= 0 {
		return utils.Error(ctx, http.StatusBadRequest, "جميع الحقول مطلوبة: name, points_count, price_in_qirsh", nil)
	}

	isActive := true
	if ctx.Request().Input("is_active") == "false" {
		isActive = false
	}

	pkg := models.AiPointPackage{
		Name:         name,
		PointsCount:  pointsCount,
		PriceInQirsh: uint64(priceInQirsh),
		IsActive:     isActive,
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&pkg); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء إنشاء الباقة", err.Error())
	}

	return ctx.Response().Json(http.StatusCreated, map[string]any{
		"success": true,
		"message": "تم إنشاء الباقة بنجاح",
		"data":    pkg,
	})
}

// UpdatePackage يعدّل باقة نقاط
// @Summary Update AI Point Package
// @Description Update an existing AI point package
// @Tags AI Wallet (Admin)
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Package ID"
// @Param name formData string false "Package Name"
// @Param points_count formData int false "Number of Points"
// @Param price_in_qirsh formData int false "Price in Qirsh"
// @Param is_active formData bool false "Active status"
// @Success 200 {object} utils.ApiResponse{data=models.AiPointPackage}
// @Router /ai/packages/{id} [put]
func (c *AiWalletController) UpdatePackage(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")
	var pkg models.AiPointPackage
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Find(&pkg, id); err != nil || pkg.ID == 0 {
		return utils.Error(ctx, http.StatusNotFound, "الباقة غير موجودة", nil)
	}

	if name := ctx.Request().Input("name"); name != "" {
		pkg.Name = name
	}
	if pc := ctx.Request().Input("points_count"); pc != "" {
		if v, err := strconv.Atoi(pc); err == nil && v > 0 {
			pkg.PointsCount = v
		}
	}
	if pq := ctx.Request().Input("price_in_qirsh"); pq != "" {
		if v, err := strconv.ParseUint(pq, 10, 64); err == nil && v > 0 {
			pkg.PriceInQirsh = v
		}
	}
	if ctx.Request().Input("is_active") != "" {
		pkg.IsActive = ctx.Request().Input("is_active") == "true"
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Save(&pkg); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء التحديث", err.Error())
	}

	return utils.Success(ctx, pkg, "تم تحديث الباقة بنجاح")
}

// AdminAddPoints يضيف نقاط يدوياً لمنصة من قبل السوبر أدمن
// @Summary Add Points Manually (Admin)
// @Description Super admin manually adds AI points to a tenant's wallet
// @Tags AI Wallet (Admin)
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id formData int true "Tenant ID"
// @Param points formData number true "Number of points to add"
// @Param description formData string false "Reason for adding points"
// @Success 200 {object} utils.ApiResponse
// @Router /ai/admin/add-points [post]
func (c *AiWalletController) AdminAddPoints(ctx http.Context) http.Response {
	tenantID := c.resolveTenantID(ctx)
	pointsStr := ctx.Request().Input("points")
	description := ctx.Request().Input("description")

	if tenantID == 0 || pointsStr == "" {
		return utils.Error(ctx, http.StatusBadRequest, "tenant_id or slug and points are required", nil)
	}

	points, err := strconv.ParseFloat(pointsStr, 64)
	if err != nil || points <= 0 {
		return utils.Error(ctx, http.StatusBadRequest, "عدد النقاط يجب أن يكون رقم موجب", nil)
	}

	if description == "" {
		description = fmt.Sprintf("إضافة يدوية من الإدارة: %.0f نقطة", points)
	}

	if err := c.walletService.AddPoints(uint(tenantID), points, description); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء إضافة النقاط", err.Error())
	}

	wallet, _ := c.walletService.GetBalance(uint(tenantID))

	return utils.Success(ctx, map[string]any{
		"tenant_id":       tenantID,
		"points_added":    points,
		"updated_balance": wallet.Balance,
		"description":     description,
	}, "تم إضافة النقاط بنجاح")
}

// AdminDeductPoints يخصم نقاط يدوياً من منصة من قبل السوبر أدمن
// @Summary Deduct Points Manually (Admin)
// @Description Super admin manually deducts AI points from a tenant's wallet
// @Tags AI Wallet (Admin)
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id formData int true "Tenant ID"
// @Param points formData number true "Number of points to deduct"
// @Param description formData string false "Reason for deducting points"
// @Success 200 {object} utils.ApiResponse
// @Router /ai/admin/deduct-points [post]
func (c *AiWalletController) AdminDeductPoints(ctx http.Context) http.Response {
	tenantID := c.resolveTenantID(ctx)
	pointsStr := ctx.Request().Input("points")
	description := ctx.Request().Input("description")

	if tenantID == 0 || pointsStr == "" {
		return utils.Error(ctx, http.StatusBadRequest, "tenant_id or slug and points are required", nil)
	}

	points, err := strconv.ParseFloat(pointsStr, 64)
	if err != nil || points <= 0 {
		return utils.Error(ctx, http.StatusBadRequest, "عدد النقاط يجب أن يكون رقم موجب", nil)
	}

	if description == "" {
		description = fmt.Sprintf("خصم يدوي من الإدارة: %.0f نقطة", points)
	}

	if err := c.walletService.DeductPoints(uint(tenantID), points, description); err != nil {
		return utils.Error(ctx, http.StatusBadRequest, err.Error(), nil)
	}

	wallet, _ := c.walletService.GetBalance(uint(tenantID))

	// Send Real-time Dashboard Event
	go func() {
		// Import "goravel/app/services/realtime" and "time"
		event := realtime.DashboardEvent{
			Type:    "ai_wallet_deduction",
			Message: fmt.Sprintf("تم خصم %.0f نقطة من محفظتك.", points),
			Data: map[string]interface{}{
				"tenant_id":       tenantID,
				"points_deducted": points,
				"new_balance":     wallet.Balance,
			},
		}
		realtime.Hub.Broadcast(event)

		// Check if balance dropped below threshold (e.g., 50 points)
		if wallet.Balance < 50 {
			alertEvent := realtime.DashboardEvent{
				Type:    "ai_wallet_alert",
				Message: fmt.Sprintf("تنبيه: رصيدك في الـ AI Wallet انخفض ووصل إلى %.0f نقطة!", wallet.Balance),
				Data: map[string]interface{}{
					"tenant_id": tenantID,
					"balance":   wallet.Balance,
				},
			}
			realtime.Hub.Broadcast(alertEvent)
		}
	}()

	return utils.Success(ctx, map[string]any{
		"tenant_id":       tenantID,
		"points_deducted": points,
		"updated_balance": wallet.Balance,
		"description":     description,
	}, "تم خصم النقاط بنجاح")
}

// AdminListWallets يعرض جميع محافظ المنصات
// @Summary List All AI Wallets (Admin)
// @Description Get all tenant AI wallets with balances
// @Tags AI Wallet (Admin)
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.ApiResponse{data=[]models.AiWallet}
// @Router /ai/admin/wallets [get]
func (c *AiWalletController) AdminListWallets(ctx http.Context) http.Response {
	var wallets []models.AiWallet
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Order("balance desc").Find(&wallets)
	return utils.Success(ctx, wallets, "تم جلب جميع المحافظ")
}

// DestroyPackage يحذف باقة نقاط
// @Summary Delete AI Point Package (Admin)
// @Description Delete an AI point package (soft: sets is_active=false)
// @Tags AI Wallet (Admin)
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Package ID"
// @Success 200 {object} utils.ApiResponse
// @Router /ai/packages/{id} [delete]
func (c *AiWalletController) DestroyPackage(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")
	var pkg models.AiPointPackage
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Find(&pkg, id); err != nil || pkg.ID == 0 {
		return utils.Error(ctx, http.StatusNotFound, "الباقة غير موجودة", nil)
	}

	if _, err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Delete(&pkg); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء الحذف", err.Error())
	}

	return utils.Success(ctx, nil, "تم حذف الباقة بنجاح")
}

// ─────────────────────────────────────────────
// TENANT APIs (Instructor) — المنصة
// ─────────────────────────────────────────────

// GetBalance يعرض الرصيد الحالي وسجل الحركات مع pagination
// @Summary Get AI Wallet Balance & Ledger
// @Description Get current AI points balance and paginated transaction history for a tenant
// @Tags AI Wallet (Tenant)
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id query int true "Tenant ID"
// @Param page query int false "Page number (default 1)"
// @Param per_page query int false "Items per page (default 20)"
// @Success 200 {object} utils.ApiResponse
// @Router /ai/balance [get]
func (c *AiWalletController) GetBalance(ctx http.Context) http.Response {
	tenantID := c.resolveTenantID(ctx)
	if tenantID == 0 {
		return utils.Error(ctx, http.StatusBadRequest, "tenant_id or slug is required", nil)
	}

	page := ctx.Request().QueryInt("page", 1)
	perPage := ctx.Request().QueryInt("per_page", 20)
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	wallet, err := c.walletService.GetBalance(uint(tenantID))
	if err != nil {
		return utils.Success(ctx, map[string]any{
			"wallet": map[string]any{
				"tenant_id":      tenantID,
				"balance":        0,
				"total_consumed": 0,
			},
			"transactions": []any{},
			"pagination": map[string]any{
				"page":     page,
				"per_page": perPage,
				"total":    0,
			},
		}, "تم جلب البيانات بنجاح")
	}

	ledger, total, _ := c.walletService.GetLedgerPaginated(uint(tenantID), page, perPage)
	if ledger == nil {
		ledger = []models.AiTransaction{}
	}

	return utils.Success(ctx, map[string]any{
		"wallet":       wallet,
		"transactions": ledger,
		"pagination": map[string]any{
			"page":     page,
			"per_page": perPage,
			"total":    total,
		},
	}, "تم جلب البيانات بنجاح")
}

// ListAvailablePackages يعرض الباقات المتاحة للشراء
// @Summary List Available AI Packages
// @Description Get active AI point packages available for purchase
// @Tags AI Wallet (Tenant)
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.ApiResponse{data=[]models.AiPointPackage}
// @Router /ai/packages/available [get]
func (c *AiWalletController) ListAvailablePackages(ctx http.Context) http.Response {
	var packages []models.AiPointPackage
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("is_active = ?", true).Order("points_count asc").Find(&packages)
	return utils.Success(ctx, packages, "تم جلب الباقات المتاحة")
}

// PurchasePackage يحاكي شراء باقة نقاط (وهمي)
// @Summary Purchase AI Point Package (Mock)
// @Description Simulates a successful package purchase and adds points to the tenant wallet
// @Tags AI Wallet (Tenant)
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id formData int true "Tenant ID"
// @Param package_id formData int true "Package ID"
// @Success 200 {object} utils.ApiResponse
// @Router /ai/purchase [post]
func (c *AiWalletController) PurchasePackage(ctx http.Context) http.Response {
	tenantID := c.resolveTenantID(ctx)
	packageID := ctx.Request().InputInt("package_id")

	if tenantID == 0 || packageID == 0 {
		return utils.Error(ctx, http.StatusBadRequest, "tenant_id or slug and package_id are required", nil)
	}

	// جلب الباقة
	var pkg models.AiPointPackage
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Find(&pkg, packageID); err != nil || pkg.ID == 0 {
		return utils.Error(ctx, http.StatusNotFound, "الباقة غير موجودة", nil)
	}

	if !pkg.IsActive {
		return utils.Error(ctx, http.StatusBadRequest, "هذه الباقة غير متاحة حالياً", nil)
	}

	// محاكاة الشراء الناجح — في الواقع هنا تتم بوابة الدفع
	description := fmt.Sprintf("شراء باقة: %s (%d نقطة)", pkg.Name, pkg.PointsCount)
	if err := c.walletService.AddPoints(uint(tenantID), float64(pkg.PointsCount), description); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "حدث خطأ أثناء إضافة النقاط", err.Error())
	}

	// جلب الرصيد المحدث
	wallet, _ := c.walletService.GetBalance(uint(tenantID))

	return utils.Success(ctx, map[string]any{
		"message":         "تم شراء الباقة بنجاح (محاكاة)",
		"package":         pkg,
		"updated_balance": wallet.Balance,
	}, "تم شراء الباقة وإضافة النقاط بنجاح")
}
