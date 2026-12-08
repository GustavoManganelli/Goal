package router

import (
	_ "example.com/goal/api/docs"
	"example.com/goal/api/internals/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// @title Goal Project API
// @version         1.0
// @description     A spents management for small groups service API in Go using Gin framework.

// @contact.email  goal.projectapp@gmail.com
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer" followed by a space and the JWT.

// @host      localhost:8080
// @BasePath  /api/v1
func Initialize(conn *gorm.DB) {
	r := gin.Default()
	r.Use(cors.Default())

	banksController := BankController(conn)
	accountsController := AccountsController(conn)
	usersController := UsersController(conn)
	authController := AuthController(conn)

	// Swagger route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", healthCheck)
		banks := v1.Group("/banks")
		{
			banks.GET("", banksController.GetBanks)
			banks.GET("/:Id", banksController.GetBankById)
			banks.POST("", banksController.AddBank)
			banks.PUT("/:Id", banksController.UpdateBank)
			banks.DELETE("/:Id", banksController.DeleteBank)
		}
		accounts := v1.Group("/accounts")
		{
			accounts.GET("/bank/:BankId", accountsController.GetAccountsByBank)
			accounts.GET("/user/:UserId", accountsController.GetAccountsByUser)
			accounts.GET("/:Id", accountsController.GetAccountById)
			accounts.POST("", accountsController.AddAccount)
			accounts.DELETE("/:Id", accountsController.DeleteAccount)
		}
		users := v1.Group("/users")
		{
			protectedUsers := users.Group("").Use(middleware.AuthMiddleware())
			users.GET("", usersController.GetUsers)
			protectedUsers.GET("/:Id", usersController.GetUserById)
			users.POST("", usersController.AddUser)
			protectedUsers.PUT("/:Id", usersController.UpdateUser)
			protectedUsers.DELETE("/:Id", usersController.DeleteUser)
		}
		login := v1.Group("/login")
		{
			protected := login.Group("").Use(middleware.AuthMiddleware())
			{
				protected.GET("/profile", authController.Profile)
			}
			login.POST("", authController.Login)
		}

	}
	r.Run(":8080")
}

// GetHealth         godoc
// @Summary Get api health
// @Description get api health status
// @Tags         Health
// @Success      200
// @Router       /health [get]
func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "API is healthy!",
	})
}
