package services

import (
	"order-stock-management/models"
	"order-stock-management/repositories"
)

type UserService interface {
	GetUsers() ([]models.User, error)
}

type userService struct {
	userRepository repositories.UserRepository
}

func NewUserService(userRepository repositories.UserRepository) UserService {
	return &userService{userRepository: userRepository}
}

func (s *userService) GetUsers() ([]models.User, error) {
	return s.userRepository.FindAll()
}
