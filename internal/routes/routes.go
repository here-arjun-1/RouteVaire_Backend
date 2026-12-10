package routes

import (
	"RouteVaire/internal/handlers"
	"RouteVaire/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, authHandler *handlers.AuthHandler, jwtSecret string) {
	r.GET("/health", handlers.Health)

	auth := r.Group("/api/v1/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.Refresh)
	auth.POST("/logout", authHandler.Logout)

	protected := r.Group("/api/v1", middleware.JWTAuth(jwtSecret))
	protected.GET("/me", authHandler.Me)
}
