package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type PayoutRequest struct {
	orm.Model
	InstructorID    uint       `gorm:"not null" json:"instructor_id"`
	RequestedAmount float64    `gorm:"not null" json:"requested_amount"`
	PayoutMethod    string     `gorm:"type:json" json:"payout_method"`
	Status          string     `gorm:"default:pending" json:"status"` // pending, transferred, rejected
	AdminNotes      string     `json:"admin_notes"`
	ProcessedAt     *time.Time `json:"processed_at"`
}
