package controllers

import (
	"encoding/json"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

type SystemConfigController struct {
}

func NewSystemConfigController() *SystemConfigController {
	return &SystemConfigController{}
}

// Index lists all system configurations
// @Summary List configs
// @Description Get all system configurations stored in MySQL
// @Tags System Configuration
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} models.SystemConfig
// @Router /configs [get]
func (r *SystemConfigController) Index(ctx http.Context) http.Response {
	var configs []models.SystemConfig
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Find(&configs)
	return ctx.Response().Json(http.StatusOK, configs)
}

// Store creates a new system configuration
// @Summary Create config
// @Description Save a new configuration key-value pair
// @Tags System Configuration
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param config_key formData string true "Unique config key"
// @Param config_value formData string true "Value of the config"
// @Success 201 {object} models.SystemConfig
// @Failure 500 {object} map[string]interface{}
// @Router /configs [post]
func (r *SystemConfigController) Store(ctx http.Context) http.Response {
	key := ctx.Request().Input("config_key")
	val := ctx.Request().Input("config_value")

	var admin models.SuperAdmin
	var adminID *uint
	if err := facades.Auth(ctx).User(&admin); err == nil {
		adminID = &admin.ID
	}

	config := models.SystemConfig{
		ConfigKey:   key,
		ConfigValue: val,
		UpdatedBy:   adminID,
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&config); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	logAdminAction(adminID, "create_config", nil, config, ctx.Request().Ip())
	return ctx.Response().Json(http.StatusCreated, config)
}

// Update modifies an existing system configuration
// @Summary Update config
// @Description Update the value of a configuration by ID
// @Tags System Configuration
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id formData int true "Config ID"
// @Param config_value formData string true "New value"
// @Success 200 {object} models.SystemConfig
// @Failure 404 {object} map[string]interface{}
// @Router /configs [put]
func (r *SystemConfigController) Update(ctx http.Context) http.Response {
	id := ctx.Request().Input("id")
	val := ctx.Request().Input("config_value")

	var config models.SystemConfig
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Find(&config, id); err != nil || config.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Config not found"})
	}

	oldVal := config.ConfigValue

	var admin models.SuperAdmin
	var adminID *uint
	if err := facades.Auth(ctx).User(&admin); err == nil {
		adminID = &admin.ID
		config.UpdatedBy = adminID
	}
	config.ConfigValue = val

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Save(&config); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	logAdminAction(adminID, "update_config", map[string]any{"config_value": oldVal}, map[string]any{"config_value": val}, ctx.Request().Ip())
	return ctx.Response().Json(http.StatusOK, config)
}

// helper func
func logAdminAction(adminID *uint, action string, oldVal any, newVal any, ip string) {
	if adminID == nil {
		return
	}
	oldStr, _ := json.Marshal(oldVal)
	newStr, _ := json.Marshal(newVal)

	facades.Orm().Query().Create(&models.AuditLog{
		AdminID:   *adminID,
		Action:    action,
		OldValue:  string(oldStr),
		NewValue:  string(newStr),
		IPAddress: ip,
	})
}
