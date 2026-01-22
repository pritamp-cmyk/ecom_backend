package service

import (
	"ecom/internal/model"
	"ecom/internal/repository"
	"errors"
)

type UserService struct {
	repo *repository.UserRepo
}

func NewUserService(repo *repository.UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(user *model.User) error {
	if user.Name == "" || user.Email == "" {
		return errors.New("name or email cannot be empty")
	}
	return s.repo.CreateUser(user)
}

func (s *UserService) FindByID(id int) (*model.User, error) {
	return s.repo.FindByID(id)
}
