package models

import (
	"github.com/goravel/framework/database/orm"
)

type SystemConfig struct {
	orm.Model
	ConfigKey   string `gorm:"column:config_key;unique" json:"config_key"`
	ConfigValue string `gorm:"column:config_value" json:"config_value"`
	UpdatedBy   *uint  `gorm:"column:updated_by" json:"updated_by"`
	orm.SoftDeletes
}
