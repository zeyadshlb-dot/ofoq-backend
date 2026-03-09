package models

import (
	"github.com/goravel/framework/database/orm"
)

type Tenant struct {
	orm.Model
	InstructorID uint   `gorm:"not null" json:"instructor_id"`
	Name         string `gorm:"not null" json:"name"`
	Slug         string `gorm:"unique;not null" json:"slug"`
	CustomDomain string `gorm:"unique" json:"custom_domain"`
	PlatformType string `gorm:"default:solo" json:"platform_type"` // solo, academy
	Status       string `gorm:"default:active" json:"status"`      // active, inactive
	MaxDevices   int    `gorm:"default:2" json:"max_devices"`
}
