package service

import (
	"notes-api/internal/core/domain"
	"notes-api/internal/core/port"
)

type UserService struct {
	repo port.UserRepository
}

func NewUserService(repo port.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(user *domain.User) error {
	return s.repo.CreateUser(user)
}

func (s *UserService) GetUserByID(id uint) (*domain.User, error) {
	return s.repo.GetUserByID(id)
}

func (s *UserService) GetUserByEmail(email string) (*domain.User, error) {
	return s.repo.GetUserByEmail(email)
}

//
// func (s *UserService) UpdateUser(user *domain.User) error {
// 	return s.repo.UpdateUser(user)
// }
//
// func (s *UserService) DeleteUser(id uint) error {
// 	return s.repo.DeleteUser(id)
// }
