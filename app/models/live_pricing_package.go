package models

import (
	"github.com/goravel/framework/database/orm"
)

type LivePricingPackage struct {
	orm.Model
	NameAr       string `gorm:"not null" json:"name_ar"`
	PriceQirsh   int    `gorm:"not null" json:"price_qirsh"`
	TotalMinutes int    `gorm:"not null" json:"total_minutes"`
	MaxCapacity  int    `gorm:"not null" json:"max_capacity"`
	IsActive     bool   `gorm:"default:true" json:"is_active"`
}
