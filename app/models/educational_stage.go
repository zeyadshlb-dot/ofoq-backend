package models

import (
	"github.com/goravel/framework/database/orm"
)

type EducationalStage struct {
	orm.Model
	TenantID         uint   `gorm:"not null" json:"tenant_id"`
	Name             string `gorm:"not null" json:"name"`
	ShortDescription string `json:"short_description"`
	ImagePath        string `json:"image_path"`
	OrderIndex       int    `gorm:"default:0" json:"order_index"`
	Status           string `gorm:"default:active" json:"status"` // active, hidden
}
