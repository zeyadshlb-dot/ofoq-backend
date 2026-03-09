package controllers

import (
	"context"

	"github.com/goravel/framework/contracts/http"
	"go.mongodb.org/mongo-driver/bson"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
)

type SystemErrorController struct {
}

func NewSystemErrorController() *SystemErrorController {
	return &SystemErrorController{}
}

// Index lists all system errors from MongoDB
// @Summary List errors
// @Description Retrieve logged exceptions and stack traces handled by the backend
// @Tags System Monitoring
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} models.SystemError
// @Failure 500 {object} map[string]interface{}
// @Router /errors [get]
func (r *SystemErrorController) Index(ctx http.Context) http.Response {
	if database.MongoClient == nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": "MongoDB not connected"})
	}

	dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	coll := database.MongoClient.Database(dbName).Collection("system_errors")

	var errors []models.SystemError
	cur, err := coll.Find(context.Background(), bson.D{})
	if err == nil {
		defer cur.Close(context.Background())
		for cur.Next(context.Background()) {
			var e models.SystemError
			if err := cur.Decode(&e); err == nil {
				errors = append(errors, e)
			}
		}
	}

	return ctx.Response().Json(http.StatusOK, errors)
}
