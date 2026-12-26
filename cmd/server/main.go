package main

import (
	"context"
	"log"

	"RouteVaire/internal/app"
	"RouteVaire/internal/config"
	"RouteVaire/internal/database"
	"RouteVaire/internal/mailer"
	"RouteVaire/internal/queue"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/tracing"
	"RouteVaire/internal/worker"
)

func main() {
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	tracer, err := tracing.Init(context.Background())
	if err != nil {
		log.Fatal("tracing failed: ", err)
	}
	defer func() {
		_ = tracer.Shutdown(context.Background())
	}()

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

	rabbit, err := queue.NewRabbitMQ(cfg.RabbitMQURL)
	if err != nil {
		log.Fatal("rabbitmq connection failed: ", err)
	}
	defer func() {
		_ = rabbit.Close()
	}()
	log.Println("rabbitmq connected")

	deliveryWorker := worker.NewDeliveryWorker(repository.NewDeliveryRepository(db), rabbit, cfg.RetryMaxAttempts, cfg.RetryBaseInterval, cfg.RetryMaxInterval)
	if err := deliveryWorker.Start(context.Background()); err != nil {
		log.Fatal("delivery worker failed: ", err)
	}

	r := app.New(cfg, db, rdb, emailClient, rabbit)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed: ", err)
	}
}
