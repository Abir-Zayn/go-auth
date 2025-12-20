package main

import (
	"go-auth/controllers"
	"go-auth/initializers"
	"go-auth/middleware"
	"os"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
	initializers.SyncDatabase()
}

func main() {
	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// Public routes (no authentication required)
	router.POST("/signup", controllers.Signup)
	router.POST("/login", controllers.Login)

	// Protected route to validate token
	router.GET("/validate", middleware.RequireAuth, controllers.Validate)

	// Protected profile routes 
	router.GET("/getuser/:id", middleware.RequireAuth, middleware.RequireOwnership, controllers.GetUser)
	router.PUT("/updateProfile/:id", middleware.RequireAuth, middleware.RequireOwnership, controllers.UpdateProfile)

	router.Run(":" + os.Getenv("PORT")) 
}
