package controllers

import (
	"context"
	"fmt"

	"github.com/goravel/framework/contracts/http"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
	"goravel/app/utils"
)

type TenantLiveController struct {
	// Dependent services
}

func NewTenantLiveController() *TenantLiveController {
	return &TenantLiveController{}
}

// resolveTenantID resolves tenant from tenant_id or slug or instructor session
func (r *TenantLiveController) resolveTenantID(ctx http.Context) int {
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
			if tenant.ID != 0 {
				tID = int(tenant.ID)
			}
		}
	}

	if tID == 0 {
		fmt.Printf("DEBUG: resolveTenantID failed. Input tenant_id: %d, Input slug: %s\n", ctx.Request().InputInt("tenant_id"), ctx.Request().Input("slug"))
	}

	return tID
}

func (r *TenantLiveController) GetWallet(ctx http.Context) http.Response {
	tenantID := r.resolveTenantID(ctx)
	if tenantID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "tenant_id or slug is required"})
	}

	var wallet models.LiveWallet
	if err := facades.Orm().Query().Where("tenant_id = ?", tenantID).FirstOrCreate(&wallet, models.LiveWallet{TenantID: uint(tenantID)}); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "Failed to retrieve wallet", err.Error())
	}

	return utils.Success(ctx, wallet, "تم جلب بيانات المحفظة بنجاح")
}

func (r *TenantLiveController) GetLedger(ctx http.Context) http.Response {
	tenantID := r.resolveTenantID(ctx)
	if tenantID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "tenant_id or slug is required"})
	}

	var ledger []models.LiveLedger
	if err := facades.Orm().Query().Where("tenant_id = ?", tenantID).Order("created_at desc").Get(&ledger); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "Failed to retrieve ledger", err.Error())
	}

	return utils.Success(ctx, ledger, "تم جلب سجل العمليات")
}

func (r *TenantLiveController) BuyPackage(ctx http.Context) http.Response {
	tenantID := r.resolveTenantID(ctx)
	if tenantID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "tenant_id or slug is required"})
	}
	pkgID := ctx.Request().InputInt("package_id")
	if pkgID == 0 {
		return utils.Error(ctx, http.StatusBadRequest, "package_id is required", nil)
	}

	var pkg models.LivePricingPackage
	if err := facades.Orm().Query().Where("id", pkgID).Where("is_active", true).First(&pkg); err != nil || pkg.ID == 0 {
		return utils.Error(ctx, http.StatusNotFound, "Package not found or inactive", nil)
	}

	// Transactions
	tx, err := facades.Orm().Query().Begin()
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Transaction failed"})
	}

	// 1. Get or create wallet
	var wallet models.LiveWallet
	err = tx.Where("tenant_id = ?", tenantID).First(&wallet)
	if err != nil {
		// Create new wallet if not found
		wallet = models.LiveWallet{
			TenantID:             uint(tenantID),
			BalanceMinutes:       0,
			CurrentCapacityLimit: 0,
		}
		if err := tx.Create(&wallet); err != nil {
			tx.Rollback()
			return utils.Error(ctx, http.StatusInternalServerError, "Failed to create wallet", err.Error())
		}
	}

	// 2. Add minutes to wallet and set limits
	fmt.Printf("Purchasing package: %s, Minutes: %d, Capacity: %d\n", pkg.NameAr, pkg.TotalMinutes, pkg.MaxCapacity)
	
	wallet.BalanceMinutes += pkg.TotalMinutes
	if pkg.MaxCapacity > wallet.CurrentCapacityLimit {
		wallet.CurrentCapacityLimit = pkg.MaxCapacity
	}
	
	if err := tx.Save(&wallet); err != nil {
		tx.Rollback()
		return utils.Error(ctx, http.StatusInternalServerError, "Failed to update wallet", err.Error())
	}

	// 3. Add ledger entry
	ledger := models.LiveLedger{
		TenantID:        uint(tenantID),
		TransactionType: "charge",
		Minutes:         pkg.TotalMinutes,
		AmountQirsh:     pkg.PriceQirsh,
		ReferenceID:     fmt.Sprintf("pkg_%d", pkgID),
	}
	if err := tx.Create(&ledger); err != nil {
		tx.Rollback()
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Failed to create ledger entry"})
	}

	tx.Commit()

	return utils.Success(ctx, wallet, "تم شراء الباقة بنجاح وإضافة الدقائق لشحن رصيد البث المباشر")
}

// StoreSession links a live session to a lesson
func (r *TenantLiveController) StoreSession(ctx http.Context) http.Response {
	var payload struct {
		LessonID uint   `json:"lesson_id"`
		Session  string `json:"session_id"` // E.g., Zoom/Custom Live ID
	}
	if err := ctx.Request().Bind(&payload); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "Invalid request"})
	}
	tenantID := r.resolveTenantID(ctx)
	if tenantID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "tenant_id or slug is required"})
	}

	// In Mongo
	collection := database.MongoClient.Database("ofoq").Collection("live_sessions")
	
	// Find the session created by LiveEngineController.Start
	var session models.LiveSession
	err := collection.FindOne(context.Background(), bson.M{"session_id": payload.Session}).Decode(&session)
	if err != nil {
		return ctx.Response().Json(http.StatusNotFound, http.Json{"error": "Session not found in Mongo"})
	}

	// Update the LessonID in Mongo
	collection.UpdateOne(context.Background(), bson.M{"_id": session.ID}, bson.M{"$set": bson.M{"lesson_id": payload.LessonID}})

	insertedID := session.ID.Hex()

	// Link in MySQL
	var lesson models.CourseLesson
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id", payload.LessonID).First(&lesson); err == nil && lesson.ID != 0 {
		lesson.Type = "live_session"
		lesson.LiveSessionID = &insertedID
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Save(&lesson)
	}

	return ctx.Response().Json(http.StatusCreated, http.Json{
		"message":  "Session linked",
		"mongo_id": insertedID,
	})
}

// GetSessionStats gets the tracking info from Mongo
func (r *TenantLiveController) GetSessionStats(ctx http.Context) http.Response {
	mongoID := ctx.Request().Input("id")
	objID, err := primitive.ObjectIDFromHex(mongoID)
	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "Invalid Session Mongo ID"})
	}

	collection := database.MongoClient.Database("ofoq").Collection("live_sessions")
	var session models.LiveSession
	err = collection.FindOne(context.Background(), bson.M{"_id": objID}).Decode(&session)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return ctx.Response().Json(http.StatusNotFound, http.Json{"error": "Session Not Found"})
		}
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Database error"})
	}

	return ctx.Response().Json(http.StatusOK, session)
}

// DeductSessionMinutes subtracts used minutes and logs it
func (r *TenantLiveController) DeductSessionMinutes(ctx http.Context) http.Response {
	tenantID := r.resolveTenantID(ctx)
	if tenantID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "tenant_id or slug is required"})
	}
	var payload struct {
		Minutes int    `json:"minutes"`
		Session string `json:"session_id"`
	}
	if err := ctx.Request().Bind(&payload); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "Invalid payload"})
	}

	tx, err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Begin()
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Transaction start failed"})
	}

	var wallet models.LiveWallet
	if err := tx.Where("tenant_id", tenantID).First(&wallet); err != nil {
		tx.Rollback()
		return ctx.Response().Json(http.StatusNotFound, http.Json{"error": "Wallet not found"})
	}

	wallet.BalanceMinutes -= payload.Minutes
	if wallet.BalanceMinutes < 0 {
		wallet.BalanceMinutes = 0
	}
	if err := tx.Save(&wallet); err != nil {
		tx.Rollback()
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Failed to update wallet"})
	}

	ledger := models.LiveLedger{
		TenantID:        uint(tenantID),
		TransactionType: "deduct",
		Minutes:         payload.Minutes,
		ReferenceID:     payload.Session,
	}
	if err := tx.Create(&ledger); err != nil {
		tx.Rollback()
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Failed to log deduction"})
	}

	tx.Commit()
	return ctx.Response().Json(http.StatusOK, http.Json{"message": "Deducted successfully", "balance": wallet.BalanceMinutes})
}

// ListAvailablePackages lists all active live streaming packages
func (r *TenantLiveController) ListAvailablePackages(ctx http.Context) http.Response {
	var packages []models.LivePricingPackage
	if err := facades.Orm().Query().Where("is_active = ?", true).Order("price_qirsh asc").Find(&packages); err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "Failed to retrieve packages", err.Error())
	}
	return utils.Success(ctx, packages, "تم جلب الباقات المتاحة")
}
