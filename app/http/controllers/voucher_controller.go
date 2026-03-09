package controllers

import (
	"crypto/rand"
	"fmt"
	"strconv"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
)

type VoucherController struct {
}

func NewVoucherController() *VoucherController {
	return &VoucherController{}
}

// Store creates a new batch of vouchers
// @Summary Create voucher batch
// @Description Generate a batch of unique voucher codes
// @Tags Vouchers
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id formData int true "Tenant ID"
// @Param batch_name formData string true "Batch Name (e.g. Library Name)"
// @Param quantity formData int true "Number of vouchers"
// @Param value formData float64 true "Value per voucher"
// @Success 201 {object} models.VoucherBatch
// @Router /vouchers/batch [post]
func (r *VoucherController) Store(ctx http.Context) http.Response {
	slug := ctx.Request().Input("slug")
	if slug == "" {
		slug = ctx.Request().Query("slug")
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	batchName := ctx.Request().Input("batch_name")
	quantity := ctx.Request().InputInt("quantity")
	value, _ := strconv.ParseFloat(ctx.Request().Input("value"), 64)

	if batchName == "" || quantity <= 0 || value <= 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid inputs"})
	}

	batch := models.VoucherBatch{
		TenantID:        tenant.ID,
		BatchName:       batchName,
		Quantity:        quantity,
		ValuePerVoucher: value,
	}

	err := facades.Orm().Transaction(func(tx orm.Query) error {
		if err := tx.Create(&batch); err != nil {
			return err
		}

		for i := 0; i < quantity; i++ {
			voucher := models.Voucher{
				TenantID: tenant.ID,
				BatchID:  batch.ID,
				Code:     r.generateSecureCode(),
				Status:   "active",
			}
			if err := tx.Create(&voucher); err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": "Failed to generate vouchers"})
	}

	return ctx.Response().Json(http.StatusCreated, batch)
}

func (r *VoucherController) generateSecureCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return fmt.Sprintf("%X-%X-%X", b[0:2], b[2:3], b[3:4])
}

// Charge student wallet using a voucher code
// @Summary Charge voucher
// @Description Student charges their wallet balance using a voucher code (Race condition protected)
// @Tags Vouchers
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param code formData string true "Voucher Code"
// @Success 200 {object} map[string]interface{}
// @Router /vouchers/charge [post]
func (r *VoucherController) Charge(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Unauthorised"})
	}

	code := ctx.Request().Input("code")
	if code == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Code is required"})
	}

	var voucher models.Voucher
	var batch models.VoucherBatch

	err := facades.Orm().Transaction(func(tx orm.Query) error {
		// 1. Lock voucher row to prevent race conditions
		err := tx.LockForUpdate().Where("code = ?", code).First(&voucher)
		if err != nil || voucher.ID == 0 {
			return fmt.Errorf("invalid or already used code")
		}

		if voucher.Status != "active" {
			return fmt.Errorf("code is not active")
		}

		// 2. Get batch to find value
		if err := tx.Where("id = ?", voucher.BatchID).First(&batch); err != nil {
			return fmt.Errorf("batch not found")
		}

		// 3. Update voucher status
		now := time.Now()
		voucher.Status = "used"
		voucher.UsedByStudentID = &student.ID
		voucher.UsedAt = &now
		if err := tx.Save(&voucher); err != nil {
			return err
		}

		// 4. Update Student Balance
		student.Balance += batch.ValuePerVoucher
		if err := tx.Save(&student); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"message": "Voucher charged successfully",
		"value":   batch.ValuePerVoucher,
	})
}

// IndexBatches lists batches for an instructor
// @Summary List batches
// @Tags Vouchers
// @Param tenant_id query int true "Tenant ID"
// @Success 200 {array} models.VoucherBatch
// @Router /vouchers/batches [get]
func (r *VoucherController) IndexBatches(ctx http.Context) http.Response {
	slug := ctx.Request().Query("slug")
	if slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Tenant slug is required"})
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var batches []models.VoucherBatch
	facades.Orm().Query().Where("tenant_id = ?", tenant.ID).Find(&batches)
	return ctx.Response().Json(http.StatusOK, batches)
}

// ShowBatchVouchers lists all vouchers for a specific batch
// @Summary List vouchers for a batch
// @Tags Vouchers
// @Param id path int true "Batch ID"
// @Param slug query string true "Tenant Slug"
// @Success 200 {array} models.Voucher
// @Router /vouchers/batches/{id}/vouchers [get]
func (r *VoucherController) ShowBatchVouchers(ctx http.Context) http.Response {
	batchID := ctx.Request().Route("id")
	slug := ctx.Request().Query("slug")

	if slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Tenant slug is required"})
	}

	var tenant models.Tenant
	if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
	}

	var batch models.VoucherBatch
	if err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", batchID, tenant.ID).First(&batch); err != nil || batch.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Batch not found"})
	}

	var vouchers []models.Voucher
	facades.Orm().Query().Where("batch_id = ? AND tenant_id = ?", batchID, tenant.ID).Find(&vouchers)

	// Optionally pre-load student information for used vouchers, if you have a relationship
	// for now just return vouchers

	return ctx.Response().Json(http.StatusOK, vouchers)
}
