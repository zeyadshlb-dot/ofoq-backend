package models

import (
	"github.com/goravel/framework/database/orm"
)

type TenantAutomationSetting struct {
	orm.Model
	TenantID        uint   `gorm:"not null" json:"tenant_id"`
	EventName       string `gorm:"not null" json:"event_name"`
	IsActive        bool   `gorm:"default:false" json:"is_active"`
	MessageTemplate string `gorm:"type:text" json:"message_template"`
}
