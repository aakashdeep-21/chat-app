package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/yourusername/chat-app/backend/internal/auth"
	"github.com/yourusername/chat-app/backend/internal/db"
	"github.com/yourusername/chat-app/backend/internal/message"
	"github.com/yourusername/chat-app/backend/internal/redisclient"
	"github.com/yourusername/chat-app/backend/internal/user"
	"github.com/yourusername/chat-app/backend/internal/ws"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env")
	}

	db.Connect()
	auth.InitFirebase()
	redisclient.Connect()

	hub := ws.NewHub()
	go hub.Run()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// WebSocket endpoint (auth via ?token= query param)
	r.GET("/ws", ws.ServeWs(hub))

	// REST API (auth via Bearer token header)
	api := r.Group("/api", auth.AuthMiddleware())
	{
		api.POST("/users/register", user.RegisterUser)
		api.GET("/users", user.GetAllUsers)
		api.GET("/messages/:userId", message.GetChatHistory)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server running on port %s", port)
	r.Run(":" + port)
}
