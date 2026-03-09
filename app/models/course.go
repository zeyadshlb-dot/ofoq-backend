package models

import (
	"github.com/goravel/framework/database/orm"
)

type Course struct {
	orm.Model
	TenantID           uint    `gorm:"not null" json:"tenant_id"`
	EducationalStageID uint    `gorm:"not null" json:"educational_stage_id"`
	Title              string  `gorm:"not null" json:"title"`
	Description        string  `gorm:"type:text" json:"description"`
	ImagePath          string  `json:"image_path"`
	ExternalLink       string  `json:"external_link"`
	PricingType        string  `gorm:"default:free" json:"pricing_type"` // free, paid
	Price              float64 `gorm:"type:decimal(10,2);default:0" json:"price"`
	DiscountPrice      float64 `gorm:"type:decimal(10,2);default:0" json:"discount_price"`
	OrderIndex         int     `gorm:"default:0" json:"order_index"`
	Status             string  `gorm:"default:active" json:"status"` // active, hidden, draft
}

func (Course) TableName() string {
	return "tenant_courses"
}
