package models

import (
	"github.com/goravel/framework/database/orm"
)

type ExamQuestion struct {
	orm.Model
	ExamID        uint    `gorm:"not null" json:"exam_id"`
	Type          string  `gorm:"not null" json:"type"`
	QuestionText  string  `gorm:"type:text;not null" json:"question_text"`
	QuestionImage string  `json:"question_image"`
	OptionsJSON   string  `gorm:"type:text" json:"options_json"`
	CorrectAnswer string  `gorm:"type:text" json:"correct_answer"`
	Points        float64 `gorm:"type:decimal(5,2);default:1" json:"points"`
	Explanation   string  `gorm:"type:text" json:"explanation"`
	OrderIndex    int     `gorm:"default:0" json:"order_index"`
}

func (ExamQuestion) TableName() string {
	return "tenant_exam_questions"
}
