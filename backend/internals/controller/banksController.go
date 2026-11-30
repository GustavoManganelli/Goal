package controller

import (
	"net/http"
	"strconv"

	"example.com/goal/backend/internals/dto"
	"example.com/goal/backend/internals/service"
	"github.com/gin-gonic/gin"
)

type banksController struct {
	banksService *service.BanksService
}

func NewBanksController(service *service.BanksService) *banksController {
	return &banksController{
		banksService: service,
	}
}

// GetBanks      godoc
// @Summary      Get all banks
// @Tags         Banks
// @Success      200
// @Router       /banks [get]
func (bc *banksController) GetBanks(c *gin.Context) {
	banks, err := bc.banksService.GetBanks()
	if err != nil {
		panic(err.Error())
	}
	c.JSON(http.StatusOK, banks)
}

// @Summary Get bank by id
// @Tags    Banks
// @Param   Id path int true "Bank Id"
// @Success 200
// @Router  /banks/{Id} [get]
func (bc *banksController) GetBankById(c *gin.Context) {
	var id int

	id, idErr := strconv.Atoi(c.Param("Id"))
	if idErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	bank, err := bc.banksService.GetBank(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bank)
}

// @Summary Create a new bank
// @Tags Banks
// @Accept json
// @Produce json
// @Param request body dto.BankRequest true "Dados do banco"
// @Success 200
// @Router /banks [post]
func (bc *banksController) AddBank(c *gin.Context) {
	var bank *dto.BankRequest

	if err := c.ShouldBindJSON(&bank); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bankResponse, err := bc.banksService.CreateBank(bank)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bankResponse)
}

// @Summary update a bank by id
// @Tags    Banks
// @Accept  json
// @Param   Id path int true "Bank Id"
// @Param   request body dto.BankRequest true "Object Data"
// @Success 200
// @Router  /banks/{Id} [put]
func (bc *banksController) UpdateBank(c *gin.Context) {
	var bank *dto.BankRequest

	id, err := strconv.Atoi(c.Param("Id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.ShouldBindJSON(&bank); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	UpdateErr := bc.banksService.UpdateBank(bank, id)
	if UpdateErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": UpdateErr.Error()})
		return
	}
	c.JSON(http.StatusOK, err)
}

// @Summary delete a bank by id
// @Tags    Banks
// @Param   Id path int true "Bank Id"
// @Success 200
// @Router  /banks/{Id} [delete]
func (bc *banksController) DeleteBank(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("Id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	DeleteErr := bc.banksService.DeleteBank(id)
	if DeleteErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": DeleteErr.Error()})
		return
	}
	c.JSON(http.StatusOK, err)
}
