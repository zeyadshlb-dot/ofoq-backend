package models

import (
	"github.com/goravel/framework/database/orm"
)

type CourseChapter struct {
	orm.Model
	CourseID    uint   `gorm:"not null" json:"course_id"`
	Title       string `gorm:"not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`
	OrderIndex  int    `gorm:"default:0" json:"order_index"`
	Status      string `gorm:"default:active" json:"status"` // active, hidden
}

func (CourseChapter) TableName() string {
	return "tenant_course_chapters"
}
