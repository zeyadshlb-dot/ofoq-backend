package repositories

import (
	"goravel/app/models"
)

// UserRepository handles data operations for users.
type UserRepository interface {
	FindByID(id uint) (*models.User, error)
	FindAll() ([]*models.User, error)
}

type userRepositoryImpl struct{}

func NewUserRepository() UserRepository {
	return &userRepositoryImpl{}
}

// FindByID fetches a single user by ID (dummy implementation)
func (r *userRepositoryImpl) FindByID(id uint) (*models.User, error) {
	// In a real application, you would use facades.Orm().Query().First()
	return &models.User{
		Name:  "Test User",
		Email: "test@example.com",
	}, nil
}

// FindAll fetches all users (dummy implementation)
func (r *userRepositoryImpl) FindAll() ([]*models.User, error) {
	users := []*models.User{
		{Name: "Alice", Email: "alice@example.com"},
		{Name: "Bob", Email: "bob@example.com"},
	}
	return users, nil
}
