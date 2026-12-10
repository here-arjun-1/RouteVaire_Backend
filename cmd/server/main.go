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

	rdb, err := database.ConnectRedis(cfg.RedisAddr)
	if err != nil {
		log.Fatal("redis connection failed: ", err)
	}
	log.Println("redis connected")

	r := app.New(cfg, db, rdb)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed: ", err)
	}
}
