package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Database
	ConnectDatabase()

	r := gin.Default()

	// Enable CORS for Frontend (Mac/Localhost)
	r.Use(cors.Default())

	// API Routes
	api := r.Group("/api")
	{
		// Auth
		api.POST("/signup", Signup)
		api.POST("/login", Login)

		// Tickets
		api.GET("/tickets", GetTickets)
		api.POST("/tickets", CreateTicket)

		// Chat
		api.POST("/messages", SaveMessage)
		api.GET("/messages/:user_id", GetMessages)

		// Admin
		api.GET("/users", GetUsers)

		// main.go (inside the api group)
        api.PUT("/tickets/:id", UpdateTicketStatus)
	}

	r.Run(":8080")
}