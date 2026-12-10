package main

import (
	"log"
	"net/http"

	"RouteVaire/internal/config"
	"RouteVaire/internal/database"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database connection failed: ", err)
	}
	log.Println("database connected")
	_ = db

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"message": "Server is running",
		})
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed: ", err)
	}
}
