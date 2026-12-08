package controller

import (
	"net/http"
	"strconv"

	"example.com/goal/api/internals/dto/accounts"
	"example.com/goal/api/internals/model"
	"example.com/goal/api/internals/service"
	"github.com/gin-gonic/gin"
)

type AccountsController struct {
	accountsService *service.AccountsService
}

func NewAccountsController(service *service.AccountsService) *AccountsController {
	return &AccountsController{
		accountsService: service,
	}
}

// GetAccountsByBank godoc
// @Summary          Get all accounts of a bank
// @Tags             Accounts
// @Param            BankId path int true "Bank Id"
// @Success          200
// @Router           /accounts/bank/{BankId} [get]
func (ac *AccountsController) GetAccountsByBank(c *gin.Context) {
	id, idErr := strconv.Atoi(c.Param("BankId"))
	if idErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": idErr})
		return
	}
	accounts, err := ac.accountsService.GetAccountsByBank(id)
	if err != nil {
		panic(err.Error())
	}
	c.JSON(http.StatusOK, accounts)
}

// GetAccountsByUser godoc
// @Summary          Get all accounts of a User
// @Tags             Accounts
// @Param            UserId path int true "User Id"
// @Success          200
// @Router           /accounts/user/{UserId} [get]
func (ac *AccountsController) GetAccountsByUser(c *gin.Context) {
	id, idErr := strconv.Atoi(c.Param("UserId"))
	if idErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": idErr})
		return
	}
	accounts, err := ac.accountsService.GetAccountsByUser(id)
	if err != nil {
		panic(err.Error())
	}
	c.JSON(http.StatusOK, accounts)
}

// @Summary Get account by id
// @Tags    Accounts
// @Param   Id path int true "Account Id"
// @Success 200
// @Router  /accounts/{Id} [get]
func (ac *AccountsController) GetAccountById(c *gin.Context) {
	var id int

	id, idErr := strconv.Atoi(c.Param("Id"))
	if idErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	account, err := ac.accountsService.GetAccount(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, account)
}

// @Summary Create a new account
// @Tags Accounts
// @Accept json
// @Produce json
// @Param request body accounts.AccountsRequest true "Account Data"
// @Success 200
// @Router /accounts [post]
func (ac *AccountsController) AddAccount(c *gin.Context) {
	var request accounts.AccountsRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account := model.Accounts{
		UserId: request.UserId,
		BankId: request.BankId,
	}

	accountResponse, err := ac.accountsService.CreateAccount(&account)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, accountResponse)
}

// @Summary delete a account by id
// @Tags    Accounts
// @Param   Id path int true "Account Id"
// @Success 200
// @Router  /accounts/{Id} [delete]
func (ac *AccountsController) DeleteAccount(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("Id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	DeleteErr := ac.accountsService.DeleteAccount(id)
	if DeleteErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": DeleteErr.Error()})
		return
	}
	c.JSON(http.StatusOK, err)
}
