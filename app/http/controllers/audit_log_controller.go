package controllers

import (
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

type AuditLogController struct {
}

func NewAuditLogController() *AuditLogController {
	return &AuditLogController{}
}

// Index lists all audit logs
// @Summary List audit logs
// @Description Get chronological logs of all critical system changes
// @Tags System Monitoring
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} models.AuditLog
// @Router /audit-logs [get]
func (r *AuditLogController) Index(ctx http.Context) http.Response {
	var logs []models.AuditLog
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Order("created_at desc").Find(&logs)
	return ctx.Response().Json(http.StatusOK, logs)
}
