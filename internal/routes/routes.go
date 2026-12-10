package routes

import (
	"RouteVaire/internal/handlers"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter(authHandler *handlers.AuthHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"message": "Server is running",
		})
	})

	auth := r.Group("/auth")
	{
		auth.POST("/signup", authHandler.SignUp)
	}

	return r
}
