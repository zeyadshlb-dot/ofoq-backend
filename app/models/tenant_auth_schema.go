package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TenantAuthSchema struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	TenantSlug        string             `bson:"tenant_slug" json:"tenant_slug"`
	CustomFields      []CustomField      `bson:"custom_fields" json:"custom_fields"`
	RegistrationRules map[string]any     `bson:"registration_rules" json:"registration_rules"`
}

type CustomField struct {
	FieldKey   string `bson:"field_key" json:"field_key"`
	Label      string `bson:"label" json:"label"`
	Type       string `bson:"type" json:"type"`
	IsRequired bool   `bson:"is_required" json:"is_required"`
}
