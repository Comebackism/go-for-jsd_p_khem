package routes

import (
	"baro-backend/controllers"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// SetupAuthRoutes registers public auth endpoints (no token required).
func SetupAuthRoutes(router *gin.Engine, db *mongo.Database) {
	userCollection := db.Collection("users")
	authController := controllers.AuthController{Collection: userCollection}

	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register", authController.Register)
		authRoutes.POST("/login", authController.Login)
	}
}
