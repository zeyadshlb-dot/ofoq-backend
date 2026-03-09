package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TenantUiLayout struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	TenantSlug string             `bson:"tenant_slug" json:"tenant_slug"`
	Theme          map[string]any     `bson:"theme" json:"theme"`
	Pages          []Page             `bson:"pages" json:"pages"`
	RegisterFields []map[string]any   `bson:"register-fields" json:"register-fields"`
}

type Page struct {
	Name   string  `bson:"name" json:"name"`
	Blocks []Block `bson:"blocks" json:"blocks"`
}

type Block struct {
	Type  string         `bson:"type" json:"type"`
	Order int            `bson:"order" json:"order"`
	Props map[string]any `bson:"props" json:"props"`
}
