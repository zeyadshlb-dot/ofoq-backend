package models

import (
	"github.com/goravel/framework/database/orm"
)

type VoucherBatch struct {
	orm.Model
	TenantID        uint    `gorm:"not null" json:"tenant_id"`
	BatchName       string  `gorm:"not null" json:"batch_name"`
	Quantity        int     `gorm:"not null" json:"quantity"`
	ValuePerVoucher float64 `gorm:"not null" json:"value_per_voucher"`
}
