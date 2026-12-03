package router

import (
	_ "example.com/goal/api/docs"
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

// @host      localhost:8080
// @BasePath  /api/v1
func Initialize(conn *gorm.DB) {
	r := gin.Default()
	r.Use(cors.Default())

	banksController := BankController(conn)
	accountsController := AccountsController(conn)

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
	}
	r.Run(":8080")
}

// GetHealth         godoc
// @Summary Get api health
// @Description get api health status
// @Tags         health
// @Success      200
// @Router       /health [get]
func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "API is healthy!",
	})
}
