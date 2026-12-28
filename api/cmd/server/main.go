package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"aaag/api/handlers"
)

func init() {
	// Load .env file if it exists (optional for production)
	_ = godotenv.Load()
}

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Wizard endpoint: generate micro-app from template selection
	router.POST("/api/generate", handlers.GenerateWizard)

	// Order creation and submission routes
	router.POST("/orders", handlers.SubmitOrder)

	// Payment webhook handler for payment confirmation
	router.POST("/webhooks/stripe", func(c *gin.Context) {
		log.Println("[STUB] Stripe webhook received (not yet processing)")
		c.JSON(200, gin.H{"received": true})
	})

	// App deployment endpoint
	router.POST("/apps/deploy", func(c *gin.Context) {
		c.JSON(501, gin.H{"error": "app deployment not yet implemented"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting API server on port %s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
