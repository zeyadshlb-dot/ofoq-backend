package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type SuperAdmin struct {
	orm.Model
	Phone       string     `gorm:"column:phone;unique" json:"phone"`
	Password    string     `gorm:"column:password" json:"-"`
	Name        string     `gorm:"column:name" json:"name"`
	Role        string     `gorm:"column:role;default:super_admin" json:"role"`
	LastLoginAt *time.Time `gorm:"column:last_login_at" json:"last_login_at"`
	orm.SoftDeletes
}
