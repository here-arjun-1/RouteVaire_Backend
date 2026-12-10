package main

import (
	"log"

	"RouteVaire/internal/app"
	"RouteVaire/internal/config"
	"RouteVaire/internal/database"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database connection failed: ", err)
	}
	log.Println("database connected")

	if err := database.Migrate(db); err != nil {
		log.Fatal("migration failed: ", err)
	}

	r := app.New(cfg, db)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("server failed: ", err)
	}
}
