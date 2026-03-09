package models

import (
	"github.com/goravel/framework/database/orm"
)

type SystemVersion struct {
	orm.Model
	VersionCode  string `gorm:"column:version_code" json:"version_code"`
	ReleaseNotes string `gorm:"column:release_notes;type:json" json:"release_notes"`
	IsCritical   bool   `gorm:"column:is_critical;default:false" json:"is_critical"`
	orm.SoftDeletes
}
