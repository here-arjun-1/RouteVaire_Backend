package main

import (
	"log"

	"RouteVaire/internal/config"
	"RouteVaire/internal/database"
	"RouteVaire/internal/handlers"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/routes"
	"RouteVaire/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database connection failed: ", err)
	}
	log.Println("database connected")

	err = db.AutoMigrate(&models.User{}, &models.RefreshToken{})
	if err != nil {
		log.Fatal("migration failed: ", err)
	}

	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)
	authService := services.NewAuthService(userRepo, tokenRepo, cfg.JWTSecret)
	authHandler := handlers.NewAuthHandler(authService)

	r := gin.Default()
	routes.Setup(r, authHandler, cfg.JWTSecret)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed: ", err)
	}
}
