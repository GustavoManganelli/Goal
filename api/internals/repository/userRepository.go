package repository

import (
	"example.com/goal/api/internals/dto/users"
	"example.com/goal/api/internals/iRepository"
	"example.com/goal/api/internals/model"
	"gorm.io/gorm"
)

type UsersRepository struct {
	db *gorm.DB
}

func NewUsersRepository(db *gorm.DB) iRepository.UserRepository {
	return &UsersRepository{db: db}
}

func (r *UsersRepository) FindByID(id int) (*model.Users, error) {
	var user model.Users
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UsersRepository) FindAll() ([]model.Users, error) {
	var users []model.Users
	err := r.db.Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UsersRepository) Create(userRequest *users.UserRequest) (*model.Users, error) {
	user := createUserRequestToModel(userRequest)
	err := r.db.Create(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UsersRepository) Update(id int, user *users.UpdateUserRequest) error {
	updatedUser := updateUserRequestToModel(user)
	err := r.db.Model(&updatedUser).Where("\"Id\" = ?", id).Updates(user).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *UsersRepository) Delete(id int) error {
	err := r.db.Delete(&model.Users{}, id).Error
	if err != nil {
		return err
	}
	return nil
}

func createUserRequestToModel(request *users.UserRequest) model.Users {
	user := model.Users{}
	user.FirstName = request.FirstName
	user.LastName = request.LastName
	user.BirthDate = request.BirthDate
	user.Email = request.Email
	user.PasswordHash = request.PasswordHash
	return user
}

func updateUserRequestToModel(request *users.UpdateUserRequest) model.Users {
	user := model.Users{}
	user.FirstName = request.FirstName
	user.LastName = request.LastName
	user.BirthDate = request.BirthDate
	return user
}
