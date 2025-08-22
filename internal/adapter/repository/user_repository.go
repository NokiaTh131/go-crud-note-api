package repository

import (
	"notes-api/internal/core/domain"
	"notes-api/internal/core/port"

	"gorm.io/gorm"
)

type UserGormRepository struct {
	db *gorm.DB
}

func NewUserGormRepository(db *gorm.DB) port.UserRepository {
	return &UserGormRepository{db: db}
}

func (u *UserGormRepository) CreateUser(user *domain.User) error {
	return u.db.Create(user).Error
}
