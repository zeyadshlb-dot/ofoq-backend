package models

import (
	"time"
)

// AiTransaction سجل حركات نقاط الذكاء الاصطناعي (Ledger غير قابل للتعديل)
type AiTransaction struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	TenantID     uint      `gorm:"not null" json:"tenant_id"`
	PointsAmount float64   `gorm:"not null" json:"points_amount"` // عدد النقاط
	Type         string    `gorm:"size:10;not null" json:"type"`  // credit أو debit
	Description  string    `gorm:"not null" json:"description"`   // وصف العملية
	CreatedAt    time.Time `json:"created_at"`
}
