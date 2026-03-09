package models

import (
	"github.com/goravel/framework/database/orm"
)

type TenantTeacher struct {
	orm.Model
	TenantID               uint    `gorm:"not null" json:"tenant_id"`
	Name                   string  `gorm:"not null" json:"name"`
	Phone                  string  `gorm:"unique;not null" json:"phone"`
	Password               string  `gorm:"not null" json:"-"`
	Subject                string  `json:"subject"`
	RevenueSharePercentage float64 `gorm:"default:0" json:"revenue_share_percentage"`
	Status                 string  `gorm:"default:active" json:"status"`
	Permissions            string  `gorm:"type:json" json:"permissions"`
}
