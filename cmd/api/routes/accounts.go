package routes

import (
	"net/http"

	"github.com/davidaaronburns/voidcore/cmd/api/utilities"
	"github.com/davidaaronburns/voidcore/internal/bytes"
	"github.com/davidaaronburns/voidcore/internal/crypto/srp6"
	"github.com/davidaaronburns/voidcore/internal/database"
	apidb "github.com/davidaaronburns/voidcore/internal/database/api"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/gin-gonic/gin"
)

type CreateAccountDto struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email" binding:"required"`
}

type AccountController struct {
	db  *database.DatabaseClient
	log *logger.Logger
}

func NewAccountController(db *database.DatabaseClient, log *logger.Logger) *AccountController {
	return &AccountController{
		db,
		log,
	}
}

func (ac *AccountController) CreateAccount(ctx *gin.Context) {
	var newAccount CreateAccountDto
	if err := ctx.ShouldBind(&newAccount); err != nil {
		utilities.ErrorResponse(ctx, http.StatusBadRequest, "Failed to parse request body", err)
		return
	}

	ac.log.Debugf("Generating srp6 salt for provided username: %v", newAccount.Username)
	salt, err := bytes.GenerateRandom(srp6.SaltSize)
	if err != nil {
		utilities.ErrorResponse(ctx, http.StatusInternalServerError, "Failed generating SRP6 salt", err)
		return
	}

	ac.log.Debugf("Generating srp6 password verifier for username: %v", newAccount.Username)
	verifier := srp6.CalculatePasswordVerifier(newAccount.Username, newAccount.Password, salt)

	ac.log.Debugf("Generated verifier: %x", verifier)
	ac.log.Debugf("Generated salt: %x", salt)
	ac.db.ExecutePrepared(
		apidb.AccountCreate,
		newAccount.Username,
		salt,
		verifier,
		newAccount.Email,
		newAccount.Email,
	)

	utilities.SuccessResponse(ctx, "Created", nil)
}
