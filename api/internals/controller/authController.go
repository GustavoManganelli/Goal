package controller

import (
	"errors"
	"net/http"

	"example.com/goal/api/internals/dto/login"
	"example.com/goal/api/internals/service"
	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(service *service.AuthService) *AuthController {
	return &AuthController{
		authService: service,
	}
}

// Login         godoc
// @Summary      Login on platform
// @Tags         Login
// @Accept       json
// @Param        request body login.LoginInput true "Object Data"
// @Success      200
// @Router       /login [post]
func (ac *AuthController) Login(c *gin.Context) {
	var input login.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := ac.authService.Authenticate(input.Email, input.Password)

	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

// GetProfile     godoc
// @Summary      Get logged in profile
// @Tags         Login
// @Security     BearerAuth
// @Success      200
// @Router       /login/profile [get]
func (ac *AuthController) Profile(c *gin.Context) {
	email, ok := c.Get("Email")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}
	emailAddress, ok := email.(string)
	if !ok || emailAddress == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	user, err := ac.authService.GetProfile(emailAddress)
	if errors.Is(err, service.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load profile"})
		return
	}

	birthDate := ""
	if user.BirthDate.Valid {
		birthDate = user.BirthDate.Time.Format("2006-01-02")
	}
	c.JSON(http.StatusOK, login.ProfileResponse{
		ID:        user.Id,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		BirthDate: birthDate,
		Email:     user.Email,
	})
}
