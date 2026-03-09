package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"goravel/app/facades"
)

var MongoClient *mongo.Client

// InitMongoDB initializes the global MongoDB client.
// Note: Standard Goravel Migrations (make:migration) apply exclusively to MySQL.
// MongoDB collections are schemaless and will be managed dynamically via this Go driver.
func InitMongoDB() {
	config := facades.Config()

	// Get MONGO_URI from env or use default
	uriRaw := config.Env("MONGO_URI", "mongodb://127.0.0.1:27017")
	uri, ok := uriRaw.(string)
	if !ok {
		uri = "mongodb://127.0.0.1:27017"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	// Ping the database to verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}

	MongoClient = client
}
