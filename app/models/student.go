package models

import (
	"github.com/goravel/framework/database/orm"
)

type Student struct {
	orm.Model
	TenantID           uint    `gorm:"not null" json:"tenant_id"`
	EducationalStageID uint    `gorm:"not null" json:"educational_stage_id"`
	Name               string  `gorm:"not null" json:"name"`
	Phone              string  `gorm:"not null" json:"phone"`
	Password           string  `gorm:"not null" json:"-"`
	Balance            float64 `gorm:"default:0" json:"balance"`
	CustomData         string  `gorm:"type:json" json:"custom_data"`
	Status             string  `gorm:"default:active" json:"status"`
	Points             int     `gorm:"default:0" json:"points"`
	EnrolledCourseIDs  []uint  `gorm:"type:json" json:"enrolled_course_ids"`
}
