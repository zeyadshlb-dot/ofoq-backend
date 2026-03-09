package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// SystemError represents a MongoDB document
// Used to store error logs, exceptions, and stack traces with flexible schema
type SystemError struct {
	ID         primitive.ObjectID `bson:"_id,omitempty"`
	Message    string             `bson:"message"`
	StackTrace string             `bson:"stack_trace"`
	File       string             `bson:"file"`
	Line       int                `bson:"line"`
	Metadata   any                `bson:"metadata,omitempty"`
	CreatedAt  primitive.DateTime `bson:"created_at"`
}
