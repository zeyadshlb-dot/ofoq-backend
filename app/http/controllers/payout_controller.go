package controllers

import (
	"fmt"
	"strconv"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

type PayoutController struct {
}

func NewPayoutController() *PayoutController {
	return &PayoutController{}
}

// RequestPayout allows instructor to request a withdrawal
// @Summary Request payout
// @Description Instructor requests to move balance to frozen for withdrawal
// @Tags Payouts
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param amount formData float64 true "Amount to withdraw"
// @Success 200 {object} models.PayoutRequest
// @Router /payouts/request [post]
func (r *PayoutController) RequestPayout(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	amount, _ := strconv.ParseFloat(ctx.Request().Input("amount"), 64)
	if amount <= 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid amount"})
	}

	var request models.PayoutRequest

	err := facades.Orm().Transaction(func(tx orm.Query) error {
		var wallet models.InstructorWallet
		if err := tx.Where("instructor_id = ?", instructor.ID).First(&wallet); err != nil {
			return fmt.Errorf("wallet not found")
		}

		if wallet.Balance < amount {
			return fmt.Errorf("insufficient balance")
		}

		// Update Wallet: Move to frozen
		wallet.Balance -= amount
		wallet.FrozenBalance += amount
		if err := tx.Save(&wallet); err != nil {
			return err
		}

		// Create Payout Request
		request = models.PayoutRequest{
			InstructorID:    instructor.ID,
			RequestedAmount: amount,
			PayoutMethod:    instructor.WithdrawalMethod,
			Status:          "pending",
		}
		return tx.Create(&request)
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusOK, request)
}

// ApprovePayout processes a payout (Super Admin only)
// @Summary Approve payout
// @Description Super Admin confirms fund transfer
// @Tags Payouts
// @Security ApiKeyAuth
// @Param id path int true "Payout Request ID"
// @Success 200 {object} models.PayoutRequest
// @Router /payouts/{id}/approve [post]
func (r *PayoutController) ApprovePayout(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var payout models.PayoutRequest

	err := facades.Orm().Transaction(func(tx orm.Query) error {
		if err := tx.Where("id = ?", id).First(&payout); err != nil {
			return fmt.Errorf("request not found")
		}

		if payout.Status != "pending" {
			return fmt.Errorf("request is not pending")
		}

		// 1. Remove from frozen balance
		var wallet models.InstructorWallet
		tx.Where("instructor_id = ?", payout.InstructorID).First(&wallet)
		wallet.FrozenBalance -= payout.RequestedAmount
		tx.Save(&wallet)

		// 2. Update status
		now := time.Now()
		payout.Status = "transferred"
		payout.ProcessedAt = &now
		return tx.Save(&payout)
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusOK, payout)
}

// RejectPayout rejects a payout request (Super Admin only)
// @Summary Reject payout
// @Description Super Admin rejects payout and returns funds to balance
// @Tags Payouts
// @Security ApiKeyAuth
// @Param id path int true "Payout Request ID"
// @Param notes formData string true "Rejection reason"
// @Success 200 {object} models.PayoutRequest
// @Router /payouts/{id}/reject [post]
func (r *PayoutController) RejectPayout(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	notes := ctx.Request().Input("notes")
	var payout models.PayoutRequest

	err := facades.Orm().Transaction(func(tx orm.Query) error {
		if err := tx.Where("id = ?", id).First(&payout); err != nil {
			return fmt.Errorf("request not found")
		}

		if payout.Status != "pending" {
			return fmt.Errorf("request is not pending")
		}

		// 1. Return to active balance
		var wallet models.InstructorWallet
		tx.Where("instructor_id = ?", payout.InstructorID).First(&wallet)
		wallet.FrozenBalance -= payout.RequestedAmount
		wallet.Balance += payout.RequestedAmount
		tx.Save(&wallet)

		// 2. Update status
		now := time.Now()
		payout.Status = "rejected"
		payout.AdminNotes = notes
		payout.ProcessedAt = &now
		return tx.Save(&payout)
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusOK, payout)
}

// IndexLists payout requests for filtering
// @Summary List payout requests
// @Tags Payouts
// @Param status query string false "Filter by status"
// @Success 200 {array} models.PayoutRequest
// @Router /payouts [get]
func (r *PayoutController) Index(ctx http.Context) http.Response {
	status := ctx.Request().Query("status")
	query := facades.Orm().Query().Scopes(scopes.TenantScope(ctx))
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var requests []models.PayoutRequest
	query.Find(&requests)

	return ctx.Response().Json(http.StatusOK, requests)
}
