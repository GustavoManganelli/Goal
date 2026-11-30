package service

import (
	"errors"

	"example.com/goal/backend/internals/dto"
	"example.com/goal/backend/internals/iRepository"
	"example.com/goal/backend/internals/model"
)

var ErrLessThan0 = errors.New("O ID não deve ser menor do que 0.")

type BanksService struct {
	bankRepository iRepository.BankRepository
}

func NewBanksService(bankRepository iRepository.BankRepository) *BanksService {
	return &BanksService{
		bankRepository: bankRepository,
	}
}

func (ps *BanksService) GetBanks() ([]model.Banks, error) {
	return ps.bankRepository.FindAll()
}

func (ps *BanksService) GetBank(id int) (*model.Banks, error) {
	if id > 0 {
		return ps.bankRepository.FindByID(id)
	}
	return nil, ErrLessThan0
}

func (ps *BanksService) CreateBank(bank *dto.BankRequest) (*model.Banks, error) {
	return ps.bankRepository.Create(bank)
}

func (ps *BanksService) UpdateBank(bank *dto.BankRequest, id int) error {
	if id > 0 {
		return ps.bankRepository.Update(id, bank)
	}
	return ErrLessThan0
}

func (ps *BanksService) DeleteBank(id int) error {
	if id > 0 {
		return ps.bankRepository.Delete(id)
	}
	return ErrLessThan0
}
