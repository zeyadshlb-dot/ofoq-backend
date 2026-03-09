package models

import (
	"github.com/goravel/framework/database/orm"
)

type CourseLesson struct {
	orm.Model
	ChapterID            uint    `gorm:"not null" json:"chapter_id"`
	Title                string  `gorm:"not null" json:"title"`
	Type                 string  `gorm:"not null" json:"type"` // video, pdf, exam
	VideoURL             string  `json:"video_url"`
	VideoDurationSeconds int     `json:"video_duration_seconds"`
	PdfPath              string  `json:"pdf_path"`
	ExamID               *uint   `json:"exam_id"`
	LiveSessionID        *string `json:"live_session_id"`
	OrderIndex           int     `gorm:"default:0" json:"order_index"`
	IsFreePreview        bool    `gorm:"default:false" json:"is_free_preview"`
	Status               string  `gorm:"default:active" json:"status"` // active, hidden
}

func (CourseLesson) TableName() string {
	return "tenant_course_lessons"
}
