package models

import (
	"github.com/goravel/framework/database/orm"
)

type Ticket struct {
	orm.Model
	TenantID uint   `gorm:"not null" json:"tenant_id"`
	Title    string `gorm:"not null" json:"title"`
	Status   string `gorm:"default:open" json:"status"`
}
