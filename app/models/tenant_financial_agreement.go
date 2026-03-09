package models

import (
	"github.com/goravel/framework/database/orm"
)

type TenantFinancialAgreement struct {
	orm.Model
	TenantID                 uint     `gorm:"unique;not null" json:"tenant_id"`
	FreeStorageGb            float64  `gorm:"default:5" json:"free_storage_gb"`
	OfoqCommissionPercentage float64  `gorm:"default:0" json:"ofoq_commission_percentage"`
	CustomGbPrice            *float64 `json:"custom_gb_price"`
}
