package middleware

import (
	"fmt"
	"net/http"

	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/gin-gonic/gin"
)

func RecoveryMiddleware(log *logger.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Errorf("Unhandled error occurred: %v", err)
				ctx.JSON(http.StatusInternalServerError, gin.H{
					"status":  http.StatusInternalServerError,
					"message": "Internal Server Error",
					"error":   fmt.Sprintf("%v", err),
				})
			}
		}()

		ctx.Next()
	}
}
