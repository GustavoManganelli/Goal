package repository

import (
	"example.com/goal/api/internals/iRepository"
	"example.com/goal/api/internals/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AccountsRepository struct {
	db *gorm.DB
}

func NewAccountsRepository(db *gorm.DB) iRepository.AccountRepository {
	return &AccountsRepository{db: db}
}

func (r *AccountsRepository) FindByID(id int) (*model.Accounts, error) {
	var model model.Accounts
	err := r.db.
		Preload("Bank").
		Preload("User").
		First(&model, id).Error
	if err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *AccountsRepository) FindByBank(bankId int) ([]model.Accounts, error) {
	var models []model.Accounts
	err := r.db.
		Preload("Bank").
		Preload("User").
		Where("\"BankId\" = ?", bankId).
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	return models, nil
}

func (r *AccountsRepository) FindByUser(userId int) ([]model.Accounts, error) {
	var models []model.Accounts
	err := r.db.
		Preload("Bank").
		Preload("User").
		Where("\"UserId\" = ?", userId).
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	return models, nil
}

func (r *AccountsRepository) Create(modelRequest *model.Accounts) (*model.Accounts, error) {
	err := r.db.
		Omit(clause.Associations).
		Create(modelRequest).Error
	if err != nil {
		return nil, err
	}
	return modelRequest, nil
}

func (r *AccountsRepository) Delete(id int) error {
	result := r.db.
		Preload("User").
		Delete(&model.Accounts{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
