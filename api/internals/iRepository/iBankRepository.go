package iRepository

import (
	"example.com/goal/api/internals/dto/banks"
	"example.com/goal/api/internals/model"
)

type BankRepository interface {
	FindByID(id int) (*model.Banks, error)
	FindAll() ([]model.Banks, error)
	Create(bank *banks.BankRequest) (*model.Banks, error)
	Update(id int, bank *banks.BankRequest) error
	Delete(id int) error
}
