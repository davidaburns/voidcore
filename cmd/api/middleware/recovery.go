package middleware

import (
	"fmt"
	"net/http"

	"github.com/davidaaronburns/voidcore/cmd/api/utilities"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/gin-gonic/gin"
)

func RecoveryMiddleware(log *logger.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Errorf("Unhandled error occurred: %v", err)
				utilities.ErrorResponse(ctx, http.StatusInternalServerError, "Internal Server Error", fmt.Errorf("%v", err))
			}
		}()

		ctx.Next()
	}
}
