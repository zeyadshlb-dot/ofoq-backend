package models

import "github.com/goravel/framework/database/orm"

type Assignment struct {
	orm.Model
	TenantID    uint    `gorm:"not null" json:"tenant_id"`
	CourseID    uint    `gorm:"not null" json:"course_id"`
	Title       string  `gorm:"not null" json:"title"`
	Description string  `gorm:"type:text" json:"description"`
	DueDate     string  `json:"due_date"`
	MaxScore    float64 `gorm:"default:100" json:"max_score"`
	Status      string  `gorm:"default:active" json:"status"` // active, closed
}
