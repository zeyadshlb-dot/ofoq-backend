package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type LessonProgress struct {
	orm.Model
	StudentID       uint       `gorm:"not null" json:"student_id"`
	LessonID        uint       `gorm:"not null" json:"lesson_id"`
	IsCompleted     bool       `gorm:"default:false" json:"is_completed"`
	ProgressSeconds int        `gorm:"default:0" json:"progress_seconds"`
	CompletedAt     *time.Time `json:"completed_at"`
}

func (LessonProgress) TableName() string {
	return "tenant_lesson_progress"
}
