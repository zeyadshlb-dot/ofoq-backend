package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// Log represents a MongoDB document
// Note: MongoDB collections represent schemaless data and will be managed dynamically via the Go driver.
// Goravel database migrations do NOT apply to MongoDB documents.
type Log struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Action    string             `bson:"action"`
	UserID    uint               `bson:"user_id"`
	CreatedAt primitive.DateTime `bson:"created_at"`
}
