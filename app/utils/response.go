package utils

import (
	"github.com/goravel/framework/contracts/http"
)

// ApiResponse is the standard structure for all API responses in the project.
// @Description Standard API Response wrapper
type ApiResponse struct {
	Success bool        `json:"success"`          // Indicates if the request was successful
	Message string      `json:"message"`          // A human-readable message
	Data    interface{} `json:"data,omitempty"`   // The actual payload/data
	Errors  interface{} `json:"errors,omitempty"` // Validation errors or detailed error info
}

// Success returns a standardized JSON response for successful operations.
func Success(ctx http.Context, data interface{}, message string) http.Response {
	return ctx.Response().Json(http.StatusOK, ApiResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error returns a standardized JSON response for failed operations.
func Error(ctx http.Context, code int, message string, errors interface{}) http.Response {
	return ctx.Response().Json(code, ApiResponse{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}
