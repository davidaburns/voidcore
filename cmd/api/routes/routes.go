package routes

import (
	"github.com/davidaaronburns/voidcore/internal/database"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, log *logger.Logger, db *database.DatabaseClient) {
	// Global Routes
	router.GET("/health", GetHealth)

	// v1 Routes
	v1 := router.Group("/v1")

	// Accounts
	accountController := NewAccountController(db, log)
	v1.POST("/accounts", accountController.CreateAccount)
}
