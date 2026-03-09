package models

import (
	"github.com/goravel/framework/database/orm"
)

type Transaction struct {
	orm.Model
	TenantID uint    `gorm:"not null" json:"tenant_id"`
	Amount   float64 `gorm:"not null" json:"amount"`
	Type     string  `gorm:"not null" json:"type"` // deposit, withdrawal
}
