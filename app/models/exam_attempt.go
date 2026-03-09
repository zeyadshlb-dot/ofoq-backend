package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type ExamAttempt struct {
	orm.Model
	ExamID      uint       `gorm:"not null" json:"exam_id"`
	StudentID   uint       `gorm:"not null" json:"student_id"`
	Score       float64    `gorm:"type:decimal(5,2);default:0" json:"score"`
	TotalPoints float64    `gorm:"type:decimal(5,2);default:0" json:"total_points"`
	Percentage  float64    `gorm:"type:decimal(5,2);default:0" json:"percentage"`
	Passed      bool       `gorm:"default:false" json:"passed"`
	Status      string     `gorm:"default:in_progress" json:"status"` // in_progress, submitted, graded
	StartedAt   time.Time  `json:"started_at"`
	SubmittedAt *time.Time `json:"submitted_at"`
}

func (ExamAttempt) TableName() string {
	return "tenant_exam_attempts"
}
