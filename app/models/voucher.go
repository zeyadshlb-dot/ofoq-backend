package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type Voucher struct {
	orm.Model
	TenantID        uint       `gorm:"not null" json:"tenant_id"`
	BatchID         uint       `gorm:"not null" json:"batch_id"`
	Code            string     `gorm:"unique;not null" json:"code"`
	Status          string     `gorm:"default:active" json:"status"` // active, used, expired
	UsedByStudentID *uint      `json:"used_by_student_id"`
	UsedAt          *time.Time `json:"used_at"`
}
