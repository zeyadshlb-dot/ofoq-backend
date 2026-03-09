package services

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
)

type DatabaseService struct {
}

func NewDatabaseService() *DatabaseService {
	return &DatabaseService{}
}

// CreateUserInMySQL saves a record to MySQL using Goravel's ORM (which uses GORM).
func (s *DatabaseService) CreateUserInMySQL(name string, email string) (*models.User, error) {
	user := models.User{
		Name:  name,
		Email: email,
	}

	// Using facades.Orm().Query() to save to the primary MySQL database.
	err := facades.Orm().Query().Create(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user in MySQL: %w", err)
	}
	return &user, nil
}

// CreateLogInMongoDB saves a log record to MongoDB using the initialized client.
func (s *DatabaseService) CreateLogInMongoDB(action string, userID uint) (*models.Log, error) {
	logDoc := models.Log{
		Action:    action,
		UserID:    userID,
		CreatedAt: primitive.NewDateTimeFromTime(time.Now()),
	}

	// Reference to the connected MongoDB database and collections dynamically.
	// You can retrieve the database name from the .env or hardcode it as needed.
	// E.g., dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	dbNameRaw := facades.Config().Env("MONGO_DATABASE", "ofoq_mongo_db")
	dbName, ok := dbNameRaw.(string)
	if !ok {
		dbName = "ofoq_mongo_db"
	}

	collection := database.MongoClient.Database(dbName).Collection("logs")

	// Save the document to MongoDB
	result, err := collection.InsertOne(context.TODO(), logDoc)
	if err != nil {
		return nil, fmt.Errorf("failed to create log in MongoDB: %w", err)
	}

	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		logDoc.ID = oid
	}

	return &logDoc, nil
}
