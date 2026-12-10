package response

import (
	"RouteVaire/pkg/apperror"
	"net/http"

	"github.com/gin-gonic/gin"
)

type body struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, body{
		Success: true,
		Data:    data,
	})
}

func Error(c *gin.Context, err *apperror.AppError) {
	c.JSON(err.Code, body{
		Success: false,
		Error:   err.Message,
	})
}
