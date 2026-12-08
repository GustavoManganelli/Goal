package repository

import (
	"errors"

	"example.com/goal/api/internals/iRepository"
	"example.com/goal/api/internals/model"
	"gorm.io/gorm"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) iRepository.AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) FindUserByEmail(email string) (*model.Users, error) {
	var user model.Users
	err := r.db.Where(`"Email" = ?`, email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
