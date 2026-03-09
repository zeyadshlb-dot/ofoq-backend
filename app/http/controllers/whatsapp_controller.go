package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	net_http "net/http"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

type WhatsappController struct {
}

func NewWhatsappController() *WhatsappController {
	return &WhatsappController{}
}

// Connect initializes a WhatsApp instance and returns QR code
// @Summary Connect WhatsApp
// @Description Creates a new Evolution API instance and returns QR code for scanning
// @Tags WhatsApp Settings
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id query int true "Tenant ID"
// @Success 200 {object} map[string]interface{}
// @Router /whatsapp/connect [get]
func (r *WhatsappController) Connect(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	if tID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Tenant ID is required"})
	}

	// 1. Check if already exists
	var instance models.WhatsappInstance
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID).First(&instance)

	if instance.ID != 0 && instance.Status == "connected" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Platform already has a connected WhatsApp session"})
	}

	// 2. Prepare instance name
	var tenant models.Tenant
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Find(&tenant, tID)
	instanceName := fmt.Sprintf("wa_%s_%d", tenant.Slug, tID)

	// 3. Create Instance on Evolution API
	evolURL := facades.Config().GetString("WHATSAPP_EVOLUTION_URL")
	apiKey := facades.Config().GetString("WHATSAPP_EVOLUTION_API_KEY")

	createURL := fmt.Sprintf("%s/instance/create", evolURL)
	payload := map[string]any{
		"instanceName": instanceName,
		"token":        "", // Evolution will generate one
		"qrcode":       true,
	}
	body, _ := json.Marshal(payload)

	req, _ := net_http.NewRequest("POST", createURL, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", apiKey)

	client := &net_http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": "Evolution API unreachable"})
	}
	defer resp.Body.Close()

	var evolResp map[string]any
	json.NewDecoder(resp.Body).Decode(&evolResp)

	// 4. Save/Update DB
	instanceToken := ""
	if hash, ok := evolResp["hash"].(map[string]any); ok {
		instanceToken = fmt.Sprintf("%v", hash["apikey"])
	}

	instance.TenantID = uint(tID)
	instance.InstanceName = instanceName
	instance.InstanceToken = instanceToken
	instance.Status = "unpaired"

	if instance.ID == 0 {
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&instance)
	} else {
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Save(&instance)
	}

	// 5. Get QR Code
	qrURL := fmt.Sprintf("%s/instance/connect/%s", evolURL, instanceName)
	reqQR, _ := net_http.NewRequest("GET", qrURL, nil)
	reqQR.Header.Set("apikey", apiKey)
	respQR, _ := client.Do(reqQR)
	defer respQR.Body.Close()

	var qrData map[string]any
	json.NewDecoder(respQR.Body).Decode(&qrData)

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"instance": instance,
		"qrcode":   qrData["base64"], // Standard Evolution base64 QR
	})
}

// GetStatus checks the current status of the WhatsApp session
// @Summary WhatsApp status
// @Description Check if the instance is connected or disconnected
// @Tags WhatsApp Settings
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id query int true "Tenant ID"
// @Success 200 {object} models.WhatsappInstance
// @Router /whatsapp/status [get]
func (r *WhatsappController) GetStatus(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	var instance models.WhatsappInstance
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID).First(&instance); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "No WhatsApp setup found"})
	}

	return ctx.Response().Json(http.StatusOK, instance)
}

// Disconnect removes the WhatsApp session
// @Summary Disconnect WhatsApp
// @Description Removes the instance from Evolution API and deletes record from DB
// @Tags WhatsApp Settings
// @Security ApiKeyAuth
// @Param tenant_id query int true "Tenant ID"
// @Success 200 {object} map[string]interface{}
// @Router /whatsapp/disconnect [delete]
func (r *WhatsappController) Disconnect(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	var instance models.WhatsappInstance
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID).First(&instance); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Session not found"})
	}

	// Logout from Evolution
	evolURL := facades.Config().GetString("WHATSAPP_EVOLUTION_URL")
	apiKey := facades.Config().GetString("WHATSAPP_EVOLUTION_API_KEY")

	logoutURL := fmt.Sprintf("%s/instance/logout/%s", evolURL, instance.InstanceName)
	req, _ := net_http.NewRequest("DELETE", logoutURL, nil)
	req.Header.Set("apikey", apiKey)
	client := &net_http.Client{}
	client.Do(req)

	// Delete from Evolution
	deleteURL := fmt.Sprintf("%s/instance/delete/%s", evolURL, instance.InstanceName)
	reqDel, _ := net_http.NewRequest("DELETE", deleteURL, nil)
	reqDel.Header.Set("apikey", apiKey)
	client.Do(reqDel)

	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Delete(&instance)

	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "WhatsApp session disconnected"})
}
