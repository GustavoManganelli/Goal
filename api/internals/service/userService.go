package service

import (
	"example.com/goal/api/internals/dto/users"
	"example.com/goal/api/internals/iRepository"
	"example.com/goal/api/internals/model"
	"example.com/goal/api/internals/utils"
)

type UsersService struct {
	userRepository iRepository.UserRepository
}

func NewUsersService(userRepository iRepository.UserRepository) *UsersService {
	return &UsersService{
		userRepository: userRepository,
	}
}

func (us *UsersService) GetUsers() ([]model.Users, error) {
	return us.userRepository.FindAll()
}

func (us *UsersService) GetUser(id int) (*model.Users, error) {
	if id > 0 {
		return us.userRepository.FindByID(id)
	}
	return nil, ErrLessThan0
}

func (us *UsersService) CreateUser(user *users.UserRequest) (*model.Users, error) {
	transformedPassword, err := utils.HashPassword(user.PasswordHash)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = transformedPassword
	return us.userRepository.Create(user)
}

func (us *UsersService) UpdateUser(user *users.UpdateUserRequest, id int) error {
	if id > 0 {
		return us.userRepository.Update(id, user)
	}
	return ErrLessThan0
}

func (us *UsersService) DeleteUser(id int) error {
	if id > 0 {
		return us.userRepository.Delete(id)
	}
	return ErrLessThan0
}
