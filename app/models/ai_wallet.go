package models

import (
	"github.com/goravel/framework/database/orm"
)

// AiWallet محفظة نقاط الذكاء الاصطناعي للمدرس/المنصة
type AiWallet struct {
	orm.Model
	TenantID      uint    `gorm:"uniqueIndex;not null" json:"tenant_id"`
	Balance       float64 `gorm:"default:0" json:"balance"`        // رصيد النقاط الحالي
	TotalConsumed float64 `gorm:"default:0" json:"total_consumed"` // إجمالي ما تم استهلاكه
}
