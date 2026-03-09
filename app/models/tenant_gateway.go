package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TenantGateway بيانات بوابة الدفع الخاصة بالمدرس (MongoDB)
// بتحتوي على المفاتيح المشفرة (Encrypted) الخاصة بالمدرس
type TenantGateway struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	TenantID    uint               `bson:"tenant_id" json:"tenant_id"`
	GatewayID   string             `bson:"gateway_id" json:"gateway_id"`   // مربوط بـ payment_gateways.gateway_id
	Credentials string             `bson:"credentials" json:"credentials"` // Encrypted JSON — المفاتيح المشفرة بـ AES-256
	IsActive    bool               `bson:"is_active" json:"is_active"`     // مفعلة؟
}
