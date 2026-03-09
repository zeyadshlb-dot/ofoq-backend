package models

import "github.com/goravel/framework/database/orm"

type AssignmentSubmission struct {
	orm.Model
	AssignmentID uint    `gorm:"not null" json:"assignment_id"`
	StudentID    uint    `gorm:"not null" json:"student_id"`
	AnswerText   string  `gorm:"type:text" json:"answer_text"`
	AnswerImage  string  `json:"answer_image"` // URL or path to uploaded image
	Score        float64 `json:"score"`
	Feedback     string  `gorm:"type:text" json:"feedback"`
	AIFeedback   string  `gorm:"type:text" json:"ai_feedback"`
	Status       string  `gorm:"default:pending" json:"status"` // pending, graded
}
