package models

import (
	"github.com/goravel/framework/database/orm"
)

type WhatsappQueue struct {
	orm.Model
	TenantID uint   `gorm:"not null" json:"tenant_id"`
	Phone    string `gorm:"not null" json:"phone"`
	Message  string `gorm:"type:text;not null" json:"message"`
	Status   string `gorm:"default:pending" json:"status"`
}

func (WhatsappQueue) TableName() string {
	return "whatsapp_queue"
}
