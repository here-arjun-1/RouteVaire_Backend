package main

import (
	"RouteVaire/internal/config"
	"RouteVaire/internal/database"
	"RouteVaire/internal/handlers"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/routes"
	"RouteVaire/internal/services"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)

	authService := services.NewAuthService(db, userRepo, tokenRepo, services.AuthConfig{
		AccessSecret:  cfg.JWTAccessSecret,
		RefreshSecret: cfg.JWTRefreshSecret,
		Issuer:        cfg.JWTIssuer,
		AccessTTL:     cfg.JWTAccessTTL,
		RefreshTTL:    cfg.JWTRefreshTTL,
	})

	authHandler := handlers.NewAuthHandler(authService, cfg)
	r := routes.SetupRouter(authHandler)

	port := cfg.Port
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatal("server failed: ", err)
	}
}