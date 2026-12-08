package service

import (
	"example.com/goal/api/internals/iRepository"
	"example.com/goal/api/internals/model"
	"example.com/goal/api/internals/utils"
)

type AuthService struct {
	authRepository iRepository.AuthRepository
}

func NewAuthService(authRepository iRepository.AuthRepository) *AuthService {
	return &AuthService{
		authRepository: authRepository,
	}
}

func (as *AuthService) Authenticate(email string, password string) (string, error) {
	user, err := as.authRepository.FindUserByEmail(email)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", ErrInvalidCredentials
	}

	if utils.CheckPasswordHash(password, user.PasswordHash) {
		token, err := utils.GenerateToken(user.Email)
		if err != nil {
			return "", err
		}
		return token, nil
	}
	return "", ErrInvalidCredentials
}

func (as *AuthService) GetProfile(email string) (*model.Users, error) {
	user, err := as.authRepository.FindUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}
