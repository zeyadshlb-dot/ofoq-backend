package models

import (
	"github.com/goravel/framework/database/orm"
)

type AttendanceSession struct {
	orm.Model
	TenantID uint   `json:"tenant_id"`
	Name     string `json:"name"`
	Date     string `json:"date"`
}

func (AttendanceSession) TableName() string {
	return "attendance_sessions"
}
