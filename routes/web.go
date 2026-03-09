package routes

import (
	"net/http"
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/http/controllers"
	videoservice "goravel/app/services/video"
)

func Web() {
	logController := controllers.NewLogController()
	facades.Route().Get("/", logController.Index)
	facades.Route().Post("/", logController.Store)

	// API Documentation (static HTML)
	facades.Route().Static("docs", "./public/docs")

	facades.Route().Static("public", "./public")

	userController := controllers.NewUserController()
	facades.Route().Get("/users", userController.Index)

	// ─────────────────────────────────────────────
	// SSE Video Stream (raw HTTP handler)
	// ─────────────────────────────────────────────
	facades.Route().Any("/api/v1/videos/{video_id}/stream", func(ctx contractshttp.Context) contractshttp.Response {
		videoID := ctx.Request().Route("video_id")
		if videoID == "" {
			return ctx.Response().Json(400, map[string]any{"error": "video_id required"})
		}

		// Use the raw http.ResponseWriter for SSE
		origin := ctx.Request().Origin()
		w := getResponseWriter(origin)
		if w != nil {
			videoservice.ServeSSE(w, origin, videoID)
		}
		return nil
	})
}

// getResponseWriter extracts the http.ResponseWriter from Gin's context
func getResponseWriter(r *http.Request) http.ResponseWriter {
	// In Goravel+Gin, the gin.Context is stored in the request context
	// The gin.ResponseWriter implements http.ResponseWriter
	ctx := r.Context()
	// Try to get gin.Context via the standard Gin key
	if ginCtx := ctx.Value(0); ginCtx != nil {
		// gin.Context stores itself at key 0
		if gc, ok := ginCtx.(interface {
			Writer() http.ResponseWriter
		}); ok {
			return gc.Writer()
		}
	}
	// Fallback: wrap with a hijacker approach
	// This shouldn't happen in normal Goravel+Gin setup
	_ = strings.TrimSpace("") // keep strings import
	return nil
}
