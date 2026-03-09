package middleware

import (
	"goravel/app/facades"

	"github.com/goravel/framework/contracts/http"
)

func Auth(guard string) http.Middleware {
	return func(ctx http.Context) {
		token := ctx.Request().Header("Authorization")
		if token == "" {
			facades.Log().Warning("Auth middleware: missing Authorization header")
			ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Missing Authorization header"})
			ctx.Request().Abort()
			return
		}

		// Let's parse the token first to get the error if any
		_, err := facades.Auth(ctx).Guard(guard).Parse(token)
		if err != nil {
			facades.Log().Errorf("Auth middleware error for guard %s: %v", guard, err)
			ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Auth failed: " + err.Error()})
			ctx.Request().Abort()
			return
		}

		if facades.Auth(ctx).Guard(guard).Check() {
			ctx.Request().Next()
			return
		}

		facades.Log().Warningf("Auth middleware check failed for guard %s without a specific parse error", guard)
		ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Unauthorized guard verify"})
		ctx.Request().Abort()
	}
}
