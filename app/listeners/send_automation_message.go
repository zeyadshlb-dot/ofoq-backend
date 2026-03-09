package listeners

import (
	"goravel/app/events"
	"goravel/app/models"
	"strings"

	"github.com/goravel/framework/contracts/event"
	"github.com/goravel/framework/facades"
)

type SendAutomationMessage struct {
}

func (receiver *SendAutomationMessage) Signature() string {
	return "send_automation_message"
}

func (receiver *SendAutomationMessage) Queue(args ...any) event.Queue {
	return event.Queue{
		Enable:     false,
		Connection: "",
		Queue:      "",
	}
}

func (receiver *SendAutomationMessage) Handle(args ...any) error {
	if len(args) == 0 {
		return nil
	}

	eventData, ok := args[0].(*events.StudentAbsence)
	if !ok {
		return nil
	}

	// Check if the setting is active
	var setting models.TenantAutomationSetting
	err := facades.Orm().Query().Where("tenant_id = ?", eventData.Student.TenantID).
		Where("event_name = ?", "student_absence").FirstOrFail(&setting)
	if err != nil || !setting.IsActive {
		return nil // Not active or not setup
	}

	// Replace template variables
	msg := strings.ReplaceAll(setting.MessageTemplate, "{student_name}", eventData.Student.Name)
	if eventData.SessionName != "" {
		msg = strings.ReplaceAll(msg, "{session_name}", eventData.SessionName)
	}

	// Push to whatsapp queue
	queue := models.WhatsappQueue{
		TenantID: eventData.Student.TenantID,
		Phone:    eventData.Student.Phone,
		Message:  msg,
		Status:   "pending",
	}

	return facades.Orm().Query().Create(&queue)
}
