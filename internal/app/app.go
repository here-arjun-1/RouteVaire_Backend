package app

import (
	"RouteVaire/internal/config"
	"RouteVaire/internal/handlers"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/routes"
	"RouteVaire/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(cfg config.Config, db *gorm.DB) *gin.Engine {
	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)

	authService := services.NewAuthService(userRepo, tokenRepo, cfg.JWTSecret)

	authHandler := handlers.NewAuthHandler(authService)

	r := gin.Default()
	routes.Setup(r, authHandler, cfg.JWTSecret)
	return r
}
