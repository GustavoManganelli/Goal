package service

import (
	"example.com/goal/api/internals/iRepository"
	"example.com/goal/api/internals/model"
)

type AccountsService struct {
	accountRepository iRepository.AccountRepository
}

func NewAccountsService(accountRepository iRepository.AccountRepository) *AccountsService {
	return &AccountsService{
		accountRepository: accountRepository,
	}
}

func (as *AccountsService) GetAccountsByBank(bankId int) ([]model.Accounts, error) {
	return as.accountRepository.FindByBank(bankId)
}

func (as *AccountsService) GetAccountsByUser(userId int) ([]model.Accounts, error) {
	return as.accountRepository.FindByUser(userId)
}

func (as *AccountsService) GetAccount(id int) (*model.Accounts, error) {
	if id > 0 {
		return as.accountRepository.FindByID(id)
	}
	return nil, ErrLessThan0
}

func (as *AccountsService) CreateAccount(account *model.Accounts) (*model.Accounts, error) {
	return as.accountRepository.Create(account)
}

func (as *AccountsService) DeleteAccount(id int) error {
	if id > 0 {
		return as.accountRepository.Delete(id)
	}
	return ErrLessThan0
}
