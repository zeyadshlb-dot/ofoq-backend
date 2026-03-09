package models

import (
	"github.com/goravel/framework/database/orm"
)

type LiveLedger struct {
	orm.Model
	TenantID        uint    `gorm:"index;not null" json:"tenant_id"`
	TransactionType string  `gorm:"not null" json:"transaction_type"` // charge, deduct
	Minutes         int     `gorm:"not null" json:"minutes"`
	AmountQirsh     int     `gorm:"default:0" json:"amount_qirsh"`
	ReferenceID     string  `json:"reference_id"` // could represent a session ID or payment ID depending on transaction type
	Tenant          *Tenant `json:"tenant,omitempty"`
}
