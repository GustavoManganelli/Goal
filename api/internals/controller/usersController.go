package controller

import (
	"net/http"
	"strconv"

	"example.com/goal/api/internals/dto/users"
	"example.com/goal/api/internals/service"
	"github.com/gin-gonic/gin"
)

type UsersController struct {
	usersService *service.UsersService
}

func NewUsersController(service *service.UsersService) *UsersController {
	return &UsersController{
		usersService: service,
	}
}

// GetUsers      godoc
// @Summary      Get all users
// @Tags         Users
// @Success      200
// @Router       /users [get]
func (uc *UsersController) GetUsers(c *gin.Context) {
	users, err := uc.usersService.GetUsers()
	if err != nil {
		panic(err.Error())
	}
	c.JSON(http.StatusOK, users)
}

// @Summary Get user by id
// @Tags    Users
// @Param   Id path int true "User Id"
// @Success 200
// @Router  /users/{Id} [get]
func (uc *UsersController) GetUserById(c *gin.Context) {
	var id int

	id, idErr := strconv.Atoi(c.Param("Id"))
	if idErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	user, err := uc.usersService.GetUser(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if !uc.ownsUser(c, user.Email) {
		return
	}
	c.JSON(http.StatusOK, user)
}

// @Summary Create a new user
// @Tags Users
// @Accept json
// @Produce json
// @Param request body users.UserRequest true "Dados da pessoa"
// @Success 200
// @Router /users [post]
func (uc *UsersController) AddUser(c *gin.Context) {
	var user *users.UserRequest

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userResponse, err := uc.usersService.CreateUser(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, userResponse)
}

// @Summary update a user by id
// @Tags    Users
// @Accept  json
// @Param   Id path int true "User Id"
// @Param   request body users.UpdateUserRequest true "Object Data"
// @Success 200
// @Router  /users/{Id} [put]
func (uc *UsersController) UpdateUser(c *gin.Context) {
	var user *users.UpdateUserRequest

	id, err := strconv.Atoi(c.Param("Id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userRecord, err := uc.usersService.GetUser(id)
	if err != nil || userRecord == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if !uc.ownsUser(c, userRecord.Email) {
		return
	}

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	UpdateErr := uc.usersService.UpdateUser(user, id)
	if UpdateErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": UpdateErr.Error()})
		return
	}
	c.JSON(http.StatusOK, err)
}

// @Summary delete a user by id
// @Tags    Users
// @Param   Id path int true "User Id"
// @Success 200
// @Router  /users/{Id} [delete]
func (uc *UsersController) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("Id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := uc.usersService.GetUser(id)
	if err != nil || user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if !uc.ownsUser(c, user.Email) {
		return
	}

	DeleteErr := uc.usersService.DeleteUser(id)
	if DeleteErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": DeleteErr.Error()})
		return
	}
	c.JSON(http.StatusOK, err)
}

func (uc *UsersController) ownsUser(c *gin.Context, email string) bool {
	identity, ok := c.Get("Email")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return false
	}
	identityEmail, ok := identity.(string)
	if !ok || identityEmail == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return false
	}
	if identityEmail != email {
		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
		return false
	}
	return true
}
