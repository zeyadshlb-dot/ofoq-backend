package controllers

import (
	"fmt"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
)

type WhatsappWebhookController struct {
}

func NewWhatsappWebhookController() *WhatsappWebhookController {
	return &WhatsappWebhookController{}
}

// Handle receives webhooks from Evolution API
// @Summary WhatsApp Webhook
// @Description Endpoint to receive status updates (connection, profile, etc) from Evolution API
// @Tags WhatsApp Settings
// @Accept json
// @Router /webhooks/whatsapp [post]
func (r *WhatsappWebhookController) Handle(ctx http.Context) http.Response {
	var payload map[string]any
	if err := ctx.Request().Bind(&payload); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid payload"})
	}

	event, _ := payload["event"].(string)
	instanceName, _ := payload["instance"].(string)

	if instanceName == "" {
		return ctx.Response().Json(http.StatusOK, map[string]any{"status": "ignored"})
	}

	var instance models.WhatsappInstance
	if err := facades.Orm().Query().Where("instance_name = ?", instanceName).First(&instance); err != nil || instance.ID == 0 {
		return ctx.Response().Json(http.StatusOK, map[string]any{"status": "instance_not_found"})
	}

	switch event {
	case "connection.update":
		if data, ok := payload["data"].(map[string]any); ok {
			status, _ := data["state"].(string)
			// Evolution states mapped: open -> connected, close -> disconnected, connecting -> connecting
			if status == "open" {
				instance.Status = "connected"
			} else if status == "close" {
				instance.Status = "disconnected"
			} else {
				instance.Status = "connecting"
			}
		}
	case "qrcode.updated":
		// Option to update status if QR is waiting
		instance.Status = "unpaired"
	case "profile.updated":
		// Update profile picture if needed
	}

	// Update connected phone if available in payload (common in 'connection.update')
	if data, ok := payload["data"].(map[string]any); ok {
		if jid, exists := data["jid"].(string); exists {
			// format: 2010... @s.whatsapp.net
			instance.ConnectedPhone = jid
		}
	}

	facades.Orm().Query().Save(&instance)

	fmt.Printf(" [WhatsApp Webhook] Instance: %s, Event: %s, Status: %s\n", instanceName, event, instance.Status)

	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Webhook processed"})
}
