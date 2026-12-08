package iRepository

import (
	"example.com/goal/api/internals/dto/users"
	"example.com/goal/api/internals/model"
)

type UserRepository interface {
	FindByID(id int) (*model.Users, error)
	FindAll() ([]model.Users, error)
	Create(user *users.UserRequest) (*model.Users, error)
	Update(id int, bank *users.UpdateUserRequest) error
	Delete(id int) error
}
