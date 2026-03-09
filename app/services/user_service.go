package services

import (
	"goravel/app/models"
	"goravel/app/repositories"
)

// UserService defines the business logic around users.
type UserService interface {
	GetAllUsers() ([]*models.User, error)
	GetUserByID(id uint) (*models.User, error)
}

type userServiceImpl struct {
	userRepo repositories.UserRepository
}

// NewUserService injects the repository into the service.
func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userServiceImpl{
		userRepo: userRepo,
	}
}

// GetAllUsers interacts with the repository to retrieve a list of users.
func (s *userServiceImpl) GetAllUsers() ([]*models.User, error) {
	return s.userRepo.FindAll()
}

func (s *userServiceImpl) GetUserByID(id uint) (*models.User, error) {
	return s.userRepo.FindByID(id)
}
