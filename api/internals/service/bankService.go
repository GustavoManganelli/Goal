package service

import (
	"example.com/goal/api/internals/dto/banks"
	"example.com/goal/api/internals/iRepository"
	"example.com/goal/api/internals/model"
)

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

func (ps *BanksService) CreateBank(bank *banks.BankRequest) (*model.Banks, error) {
	return ps.bankRepository.Create(bank)
}

func (ps *BanksService) UpdateBank(bank *banks.BankRequest, id int) error {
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
