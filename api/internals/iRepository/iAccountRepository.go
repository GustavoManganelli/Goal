package iRepository

import (
	"example.com/goal/api/internals/model"
)

type AccountRepository interface {
	FindByID(id int) (*model.Accounts, error)
	FindByBank(bankId int) ([]model.Accounts, error)
	FindByUser(userId int) ([]model.Accounts, error)
	Create(bank *model.Accounts) (*model.Accounts, error)
	Delete(id int) error
}
