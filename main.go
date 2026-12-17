package main

import (
	"event-app/config"
	"event-app/controllers"
	"event-app/middlewares"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main(){
  err := godotenv.Load()
  if err != nil {
    log.Fatal("Error loading .env file")
  }

	config.ConnectDB()

	server := gin.Default()

	// Route
	api := server.Group("/api")
	{
		// api.POST("/events", controllers.CreateEvent)
		// api.GET("/events", controllers.GetEvents)
		// api.GET("/events/:id", controllers.GetEventById)
		// api.PUT("/events/:id", controllers.UpdateEvent)
		// api.DELETE("/events/:id", controllers.DeleteEvent)
		
		api.POST("/auth/register", controllers.RegisterUser)
		api.POST("/auth/login", controllers.LoginUser)

		protected := api.Group("/")
		protected.Use(middlewares.RequireAuth())
		{
			protected.GET("/auth/me", controllers.GetCurrentUser)
			protected.POST("/events", controllers.CreateEvent)
			protected.GET("/events", controllers.GetEvents)
			protected.GET("/events/:id", controllers.GetEventById)
			protected.PUT("/events/:id", controllers.UpdateEvent)
			protected.DELETE("/events/:id", controllers.DeleteEvent)
		}
	}

	server.Run(":8080")
}

