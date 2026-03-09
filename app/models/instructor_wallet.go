package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type InstructorWallet struct {
	orm.Model
	InstructorID  uint       `gorm:"unique;not null" json:"instructor_id"`
	Balance       float64    `gorm:"default:0" json:"balance"`
	FrozenBalance float64    `gorm:"default:0" json:"frozen_balance"`
	TotalSpent    float64    `gorm:"default:0" json:"total_spent"`
	LastChargedAt *time.Time `json:"last_charged_at"`
}
