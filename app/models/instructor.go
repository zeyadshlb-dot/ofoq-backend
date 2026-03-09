package models

import (
	"github.com/goravel/framework/database/orm"
)

type Instructor struct {
	orm.Model
	Phone            string `gorm:"unique;not null" json:"phone"`
	Password         string `gorm:"not null" json:"-"`
	Name             string `gorm:"not null" json:"name"`
	Email            string `json:"email"`
	NationalID       string `gorm:"unique;not null" json:"national_id"`
	Bio              string `json:"bio"`
	WithdrawalMethod string `gorm:"type:json" json:"withdrawal_method"`
	Status           string `gorm:"default:active" json:"status"`
}
