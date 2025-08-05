package routes

import (
	"gotodo/internal/features/auth"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(router *gin.Engine, db *mongo.Database) {
	// API v1 routes
	api := router.Group("/api/v1")
	{
		// Auth routes - public endpoints
		auth.RegisterRoutes(api, db)

		// Todo routes will be added here later
		// todos.RegisterRoutes(api, db)
	}
}
