package iRepository

import (
	"example.com/goal/api/internals/model"
)

type AuthRepository interface {
	FindUserByEmail(email string) (*model.Users, error)
}
