package service

import (
	"errors"
	"fmt"
	"gin-learning-api/internal/domain"
	"gin-learning-api/internal/repository"
)

type UserService struct {
	repository repository.UserRepository
}
type UserServiceInterface interface {
	CreateUser(user *domain.User) error
	FindAllUsers() ([]*domain.User, error)
	FindUserByID(id uint) (*domain.User, error)
	UpdateUser(user *domain.User) error
	DeleteUser(id uint) error
}

func NewUserService(repository repository.UserRepository) *UserService {
	return &UserService{repository: repository}
}

var (
	ErrInvalidInput = errors.New("invalid user input")
	ErrUserNotFound = errors.New("user not found")
)

func (s *UserService) CreateUser(userName, email string) (*domain.User, error) {
	if userName == "" || email == "" {
		return nil, ErrInvalidInput

	}
	user := &domain.User{
		Name:  userName,
		Email: email,
	}
	err := s.repository.Create(user)
	if err != nil {
		return nil, fmt.Errorf("Failed to create account: %v", err)
	}
	return user, nil
}
func (s *UserService) FindAllUsers() ([]*domain.User, error) {
	return s.repository.FindAll()

}
func (s *UserService) FindUserByID(id uint) (*domain.User, error) {
	user, err := s.repository.FindByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}
func (s *UserService) UpdateUser(user *domain.User) (*domain.User, error) {
	if user.Name == "" || user.Email == "" {
		return nil, fmt.Errorf("Name and Email are required")
	}
	err := s.repository.Update(user)
	if err != nil {
		return nil, fmt.Errorf("Failed to update user: %v", err)
	}
	return user, nil
}
func (s *UserService) DeleteUser(id uint) error {
	user, err := s.repository.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}
	return s.repository.Delete(id)
}
