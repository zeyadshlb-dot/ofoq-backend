package models

import (
	"github.com/goravel/framework/database/orm"
)

// AiPointPackage باقة نقاط ذكاء اصطناعي (تُدار من الإدارة)
type AiPointPackage struct {
	orm.Model
	Name         string `gorm:"not null" json:"name"`           // اسم الباقة
	PointsCount  int    `gorm:"not null" json:"points_count"`   // عدد النقاط
	PriceInQirsh uint64 `gorm:"not null" json:"price_in_qirsh"` // السعر بالقروش
	IsActive     bool   `gorm:"default:true" json:"is_active"`  // مفعلة أم لا
}
