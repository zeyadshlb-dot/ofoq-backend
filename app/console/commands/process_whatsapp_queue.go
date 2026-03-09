package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"goravel/app/facades"
	"goravel/app/models"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
)

type ProcessWhatsappQueue struct {
}

// Signature The name and signature of the console command.
func (r *ProcessWhatsappQueue) Signature() string {
	return "app:process-whatsapp-queue"
}

// Description The console command description.
func (r *ProcessWhatsappQueue) Description() string {
	return "Process pending WhatsApp messages via Next.js backend"
}

// Extend The console command extend.
func (r *ProcessWhatsappQueue) Extend() command.Extend {
	return command.Extend{Category: "whatsapp"}
}

// Handle Execute the console command.
func (r *ProcessWhatsappQueue) Handle(ctx console.Context) error {
	var queueList []models.WhatsappQueue

	// Fetch up to 20 pending messages (to avoid rate limiting/overload)
	err := facades.Orm().Query().Where("status = ?", "pending").Limit(20).Get(&queueList)
	if err != nil {
		return err
	}

	for _, msg := range queueList {
		// Find tenant to get the correct session domain
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("id = ?", msg.TenantID).First(&tenant); err != nil {
			msg.Status = "failed"
			facades.Orm().Query().Save(&msg)
			continue
		}

		// Next.js WhatsApp Manager uses the tenant slug as the session ID, NOT the full domain
		sessionDomain := tenant.Slug

		// Prepare payload for Next.js WhatsApp automation API
		automationType := "custom"
		var dataMap map[string]any

		if strings.Contains(msg.Message, "|{") {
			parts := strings.SplitN(msg.Message, "|", 2)
			automationType = parts[0]
			json.Unmarshal([]byte(parts[1]), &dataMap)
		} else {
			dataMap = map[string]any{
				"customMessage": msg.Message,
			}
		}

		payload := map[string]any{
			"session":        sessionDomain,
			"phone":          msg.Phone,
			"automationType": automationType,
			"data":           dataMap,
		}

		jsonData, _ := json.Marshal(payload)

		// Send POST request to Next.js API running on localhost:3001
		apiURL := facades.Config().Env("NEXTJS_INTERNAL_API_URL", "http://127.0.0.1:3001").(string) + "/api/whatsapp/automation"
		resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(jsonData))

		if err != nil {
			facades.Log().Errorf("[WhatsApp Process] HTTP Request Failed: %v", err)
			continue // keep it pending, attempt later
		}

		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode == 200 {
			msg.Status = "sent"
		} else {
			msg.Status = "failed"
			facades.Log().Errorf("[WhatsApp Process] Failed to send message (ID: %d): %s", msg.ID, string(respBody))
		}

		facades.Orm().Query().Save(&msg)
		fmt.Printf("Processed WhatsApp Queue ID: %d, Phone: %s, Status: %s\n", msg.ID, msg.Phone, msg.Status)
	}

	return nil
}
