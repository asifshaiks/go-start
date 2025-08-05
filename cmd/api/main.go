package main

import (
	"context"
	"gotodo/internal/config"
	"gotodo/internal/database"
	"gotodo/internal/middleware"
	"gotodo/internal/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to MongoDB
	client, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer client.Disconnect(context.Background())

	// Get database
	db := client.Database(cfg.MongoDB)
	log.Println("✅ Connected to MongoDB!")

	// Setup Gin
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":   "ok",
			"database": "connected",
		})
	})

	// Register all routes
	routes.RegisterRoutes(router, db)

	log.Printf("🚀 Server starting on port %s...", cfg.Port)
	router.Run(":" + cfg.Port)
}
