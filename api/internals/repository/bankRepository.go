package repository

import (
	"errors"
	"time"

	"example.com/goal/backend/internals/dto"
	"example.com/goal/backend/internals/iRepository"
	"example.com/goal/backend/internals/model"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("registro não encontrado.")

type BanksRepository struct {
	db *gorm.DB
}

func NewBanksRepository(db *gorm.DB) iRepository.BankRepository {
	return &BanksRepository{db: db}
}

func (r *BanksRepository) FindByID(id int) (*model.Banks, error) {
	var bank model.Banks
	err := r.db.First(&bank, id).Error
	if err != nil {
		return nil, ErrNotFound
	}
	return &bank, nil
}

func (r *BanksRepository) FindAll() ([]model.Banks, error) {
	var banks []model.Banks
	err := r.db.Find(&banks).Error
	if err != nil {
		return nil, err
	}
	return banks, nil
}

func (r *BanksRepository) Create(bankRequest *dto.BankRequest) (*model.Banks, error) {
	bank := requestToModel(bankRequest)
	err := r.db.Create(&bank).Error
	if err != nil {
		return nil, err
	}
	return &bank, nil
}

func (r *BanksRepository) Update(id int, bank *dto.BankRequest) error {
	updatedBank := requestToModel(bank)
	updateUtil(updatedBank)
	err := r.db.Model(&updatedBank).Where("\"Id\" = ?", id).Updates(bank).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *BanksRepository) Delete(id int) error {
	err := r.db.Delete(&model.Banks{}, id).Error
	if err != nil {
		return err
	}
	return nil
}

func requestToModel(request *dto.BankRequest) model.Banks {
	bank := model.Banks{}
	bank.Name = request.Name
	return bank
}

func updateUtil(bank model.Banks) {
	bank.UpdatedBy = "Mock"
	bank.UpdatedAt = time.Now()
}
