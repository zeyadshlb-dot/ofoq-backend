package models

import (
	"github.com/goravel/framework/database/orm"
)

type CourseSchedule struct {
	orm.Model
	TenantID           uint   `gorm:"not null" json:"tenant_id"`
	EducationalStageID uint   `gorm:"not null" json:"educational_stage_id"`
	CourseID           uint   `gorm:"not null" json:"course_id"`
	DayOfWeek          string `gorm:"not null" json:"day_of_week"` // saturday, sunday, monday, ...
	StartTime          string `json:"start_time"`                  // HH:MM
	EndTime            string `json:"end_time"`                    // HH:MM
	InstructorName     string `json:"instructor_name"`
	Location           string `json:"location"` // online, center name, etc.
	OrderIndex         int    `gorm:"default:0" json:"order_index"`
	Status             string `gorm:"default:active" json:"status"` // active, hidden
}

func (CourseSchedule) TableName() string {
	return "tenant_course_schedules"
}
