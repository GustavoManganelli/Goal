package iRepository

import (
	"example.com/goal/api/internals/dto"
	"example.com/goal/api/internals/model"
)

type BankRepository interface {
	FindByID(id int) (*model.Banks, error)
	FindAll() ([]model.Banks, error)
	Create(bank *dto.BankRequest) (*model.Banks, error)
	Update(id int, bank *dto.BankRequest) error
	Delete(id int) error
}
