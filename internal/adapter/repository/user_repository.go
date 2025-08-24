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

func (u *UserGormRepository) GetUserByID(id uint) (*domain.User, error) {
	var user domain.User
	if err := u.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserGormRepository) GetUserByEmail(email string) (*domain.User, error) {
	var user domain.User
	if err := u.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserGormRepository) UpdateUser(user *domain.User) error {
	return u.db.Model(&user).Updates(user).Error
}

func (u *UserGormRepository) DeleteUserByID(id uint) error {
	return u.db.Delete(&domain.User{}, id).Error
}
