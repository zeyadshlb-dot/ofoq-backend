package models

import (
	"github.com/goravel/framework/database/orm"
)

type WhatsappInstance struct {
	orm.Model
	TenantID       uint   `gorm:"unique;not null" json:"tenant_id"`
	InstanceName   string `gorm:"unique;not null" json:"instance_name"`
	InstanceToken  string `gorm:"not null" json:"instance_token"`
	ConnectedPhone string `json:"connected_phone"`
	Status         string `gorm:"default:unpaired" json:"status"` // unpaired, connecting, connected, disconnected
	ProfilePicture string `json:"profile_picture"`
}
