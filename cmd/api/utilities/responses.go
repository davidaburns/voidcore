package utilities

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ApiResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

func SuccessResponse(ctx *gin.Context, message string, data any) {
	ctx.JSON(http.StatusOK, ApiResponse{
		Code:    http.StatusOK,
		Message: message,
		Data:    data,
	})
}

func ErrorResponse(ctx *gin.Context, code int, message string, err error) {
	ctx.JSON(code, ApiResponse{
		Code:    code,
		Message: message,
		Error:   err.Error(),
	})
}
