package repository

import (
	"time"

	"example.com/goal/api/internals/dto/banks"
	"example.com/goal/api/internals/iRepository"
	"example.com/goal/api/internals/model"
	"gorm.io/gorm"
)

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
		return nil, err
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

func (r *BanksRepository) Create(bankRequest *banks.BankRequest) (*model.Banks, error) {
	bank := requestToModel(bankRequest)
	err := r.db.Create(&bank).Error
	if err != nil {
		return nil, err
	}
	return &bank, nil
}

func (r *BanksRepository) Update(id int, bank *banks.BankRequest) error {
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

func requestToModel(request *banks.BankRequest) model.Banks {
	bank := model.Banks{}
	bank.Name = request.Name
	return bank
}

func updateUtil(bank model.Banks) {
	bank.UpdatedBy = "Mock"
	bank.UpdatedAt = time.Now()
}
