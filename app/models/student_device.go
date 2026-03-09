package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type StudentDevice struct {
	orm.Model
	TenantID          uint       `gorm:"not null" json:"tenant_id"`
	StudentID         uint       `gorm:"not null" json:"student_id"`
	DeviceFingerprint string     `gorm:"not null" json:"device_fingerprint"`
	DeviceName        string     `gorm:"not null" json:"device_name"`
	DeviceType        string     `json:"device_type"` // mobile, desktop, tablet
	LastLoginAt       *time.Time `json:"last_login_at"`
}
