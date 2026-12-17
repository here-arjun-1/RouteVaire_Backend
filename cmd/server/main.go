package main

import (
	"log"

	"RouteVaire/internal/app"
	"RouteVaire/internal/config"
	"RouteVaire/internal/database"
	"RouteVaire/internal/mailer"
	"RouteVaire/internal/queue"
)

func main() {
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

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

	m := mailer.New(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
	emailClient := queue.NewEmailClient(cfg.RedisAddr, cfg.RedisPassword)
	defer func() {
		_ = emailClient.Close()
	}()

	emailWorker := queue.NewEmailWorker(cfg.RedisAddr, cfg.RedisPassword, m)
	if err := emailWorker.Start(); err != nil {
		log.Fatal("email worker failed: ", err)
	}
	defer emailWorker.Shutdown()

	r := app.New(cfg, db, rdb, emailClient)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed: ", err)
	}
}
