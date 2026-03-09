package controllers

import (
	"context"
	"time"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/support"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
)

type LogController struct {
}

func NewLogController() *LogController {
	return &LogController{}
}

// Index renders the main page with a list of logs
func (r *LogController) Index(ctx http.Context) http.Response {
	var logs []models.Log

	if database.MongoClient != nil {
		coll := database.MongoClient.Database(facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")).Collection("logs")

		// Fetch latest logs
		cur, err := coll.Find(context.Background(), bson.D{})
		if err == nil {
			defer cur.Close(context.Background())
			for cur.Next(context.Background()) {
				var l models.Log
				if err := cur.Decode(&l); err == nil {
					logs = append(logs, l)
				}
			}
		}
	}

	return ctx.Response().View().Make("welcome.tmpl", map[string]any{
		"version": support.Version,
		"logs":    logs,
	})
}

// Store saves a new log from the form
func (r *LogController) Store(ctx http.Context) http.Response {
	action := ctx.Request().Input("action")

	if action != "" && database.MongoClient != nil {
		coll := database.MongoClient.Database(facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")).Collection("logs")

		newLog := models.Log{
			Action:    action,
			UserID:    1, // example user ID
			CreatedAt: primitive.NewDateTimeFromTime(time.Now()),
		}

		_, err := coll.InsertOne(context.Background(), newLog)
		if err != nil {
			facades.Log().Errorf("Failed to insert log: %v", err)
		}
	}

	// Redirect back to main page
	return ctx.Response().Redirect(302, "/")
}
