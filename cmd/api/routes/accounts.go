package routes

import (
	"net/http"

	"github.com/davidaaronburns/voidcore/internal/database"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/gin-gonic/gin"
)

type AccountController struct {
	db *database.DatabaseClient
	log *logger.Logger
}

func NewAccountController(db *database.DatabaseClient, log *logger.Logger) *AccountController {
	return &AccountController{
		db,
		log,
	}
}

func (ac *AccountController) CreateAccount(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{
		"status": "Created",
	})
}
