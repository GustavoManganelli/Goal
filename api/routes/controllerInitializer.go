package router

import (
	"example.com/goal/api/internals/controller"
	"example.com/goal/api/internals/repository"
	"example.com/goal/api/internals/service"
	"gorm.io/gorm"
)

func BankController(conn *gorm.DB) *controller.BanksController {
	banksRepository := repository.NewBanksRepository(conn)
	banksService := service.NewBanksService(banksRepository)
	return controller.NewBanksController(banksService)
}

func AccountsController(conn *gorm.DB) *controller.AccountsController {
	accountsRepository := repository.NewAccountsRepository(conn)
	accountsService := service.NewAccountsService(accountsRepository)
	return controller.NewAccountsController(accountsService)
}

func UsersController(conn *gorm.DB) *controller.UsersController {
	usersRepository := repository.NewUsersRepository(conn)
	usersService := service.NewUsersService(usersRepository)
	return controller.NewUsersController(usersService)
}

func AuthController(conn *gorm.DB) *controller.AuthController {
	authRepository := repository.NewAuthRepository(conn)
	authService := service.NewAuthService(authRepository)
	return controller.NewAuthController(authService)
}
