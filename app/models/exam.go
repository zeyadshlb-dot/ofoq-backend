package models

import (
	"github.com/goravel/framework/database/orm"
)

type Exam struct {
	orm.Model
	TenantID             uint    `gorm:"not null" json:"tenant_id"`
	Title                string  `gorm:"not null" json:"title"`
	Description          string  `gorm:"type:text" json:"description"`
	DurationMinutes      int     `gorm:"default:0" json:"duration_minutes"`
	MaxAttempts          int     `gorm:"default:0" json:"max_attempts"`
	PassingScore         float64 `gorm:"type:decimal(5,2);default:60" json:"passing_score"`
	ShuffleQuestions     bool    `gorm:"default:false" json:"shuffle_questions"`
	ShuffleOptions       bool    `gorm:"default:false" json:"shuffle_options"`
	ShowCorrectAnswers   bool    `gorm:"default:true" json:"show_correct_answers"`
	ShowScoreAfterSubmit bool    `gorm:"default:true" json:"show_score_after_submit"`
	Status               string  `gorm:"default:active" json:"status"`
}

func (Exam) TableName() string {
	return "tenant_exams"
}
