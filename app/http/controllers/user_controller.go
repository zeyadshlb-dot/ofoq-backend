package controllers

import (
	"github.com/goravel/framework/contracts/http"

	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/app/utils"
)

// UserController handles HTTP requests for user resources.
type UserController struct {
	userService services.UserService
}

// NewUserController wires the repository and service, then returns the controller.
func NewUserController() *UserController {
	// Manual dependency injection for clean architecture
	userRepo := repositories.NewUserRepository()
	userService := services.NewUserService(userRepo)

	return &UserController{
		userService: userService,
	}
}

// Index retrieves a list of all users.
func (r *UserController) Index(ctx http.Context) http.Response {
	users, err := r.userService.GetAllUsers()
	if err != nil {
		return utils.Error(ctx, 500, "Failed to retrieve users", nil)
	}

	return utils.Success(ctx, users, "Users retrieved successfully")
}

// Show retrieves a single user (Dummy implementation placeholder)
func (r *UserController) Show(ctx http.Context) http.Response {
	// e.g., id := ctx.Request().Input("id")
	user, err := r.userService.GetUserByID(1)
	if err != nil {
		return utils.Error(ctx, 404, "User not found", nil)
	}

	return utils.Success(ctx, user, "User retrieved successfully")
}
