package exceptions

import (
	"context"
	"runtime"
	"time"

	"github.com/goravel/framework/contracts/http"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
)

func Report(ctx http.Context, err error) {
	if database.MongoClient == nil {
		return
	}

	// Capture stack trace
	stack := make([]byte, 2048)
	length := runtime.Stack(stack, false)
	stackTrace := string(stack[:length])

	_, file, line, _ := runtime.Caller(2) // adjust as needed

	dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	coll := database.MongoClient.Database(dbName).Collection("system_errors")

	systemError := models.SystemError{
		Message:    err.Error(),
		StackTrace: stackTrace,
		File:       file,
		Line:       line,
		CreatedAt:  primitive.NewDateTimeFromTime(time.Now()),
	}

	_, _ = coll.InsertOne(context.Background(), systemError)
}
