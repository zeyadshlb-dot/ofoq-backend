package models

import (
	"github.com/goravel/framework/database/orm"
)

type LiveWallet struct {
	orm.Model
	TenantID             uint    `gorm:"uniqueIndex;not null" json:"tenant_id"`
	BalanceMinutes       int     `gorm:"default:0" json:"balance_minutes"`
	CurrentCapacityLimit int     `gorm:"default:0" json:"current_capacity_limit"`
	Tenant               *Tenant `json:"tenant,omitempty"`
}
