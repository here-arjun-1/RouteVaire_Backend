package routes

import (
	"RouteVaire/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	health := handlers.NewHealthHandler()
	r.GET("/health", health.Health)

	return r
}
