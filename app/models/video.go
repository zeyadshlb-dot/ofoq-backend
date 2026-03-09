package models

import (
	"github.com/goravel/framework/database/orm"
)

type Video struct {
	orm.Model
	TenantID        uint   `gorm:"not null" json:"tenant_id"`
	VideoID         string `gorm:"not null" json:"video_id"`
	OriginalName    string `gorm:"not null" json:"original_name"`
	Status          string `gorm:"default:pending" json:"status"`
	Progress        int    `gorm:"default:0" json:"progress"`
	DurationSeconds int    `gorm:"default:0" json:"duration_seconds"`
	FileSizeBytes   int64  `gorm:"default:0" json:"file_size_bytes"`
	VideoURL        string `json:"video_url"`
	ErrorMessage    string `gorm:"type:text" json:"error_message"`
	LessonID        *uint  `json:"lesson_id"`
}

func (Video) TableName() string {
	return "tenant_videos"
}
