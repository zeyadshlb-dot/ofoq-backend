package models

import (
	"github.com/goravel/framework/database/orm"
)

type AuditLog struct {
	orm.Model
	AdminID   uint   `gorm:"column:admin_id" json:"admin_id"`
	Action    string `gorm:"column:action" json:"action"`
	OldValue  string `gorm:"column:old_value;type:json" json:"old_value"`
	NewValue  string `gorm:"column:new_value;type:json" json:"new_value"`
	IPAddress string `gorm:"column:ip_address" json:"ip_address"`
}
