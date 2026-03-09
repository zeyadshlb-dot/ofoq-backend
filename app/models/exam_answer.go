package models

import (
	"github.com/goravel/framework/database/orm"
)

type ExamAnswer struct {
	orm.Model
	AttemptID    uint    `gorm:"not null" json:"attempt_id"`
	QuestionID   uint    `gorm:"not null" json:"question_id"`
	AnswerText   string  `gorm:"type:text" json:"answer_text"`
	AnswerJSON   string  `gorm:"type:text" json:"answer_json"`
	IsCorrect    bool    `gorm:"default:false" json:"is_correct"`
	PointsEarned float64 `gorm:"type:decimal(5,2);default:0" json:"points_earned"`
}

func (ExamAnswer) TableName() string {
	return "tenant_exam_answers"
}
