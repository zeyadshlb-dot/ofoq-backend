package http

import (
	"github.com/goravel/framework/contracts/http"
)

type Kernel struct {
}

// Middleware returns the global middleware stack.
func (kernel Kernel) Middleware() []http.Middleware {
	return []http.Middleware{
		// Note for Goravel v1.14+:
		// The built-in CORS middleware is automatically applied globally by the Goravel Gin driver
		// based on the configuration in "config/cors.go".
		// You do not need to register it manually here unless using a custom CORS logic.
	}
}

// Global middleware in Goravel v1.14+ can also be applied directly
// via facades.Route().GlobalMiddleware() inside bootstrap or routes files,
// but defining it here in Kernel maintains a clean structural pattern.
