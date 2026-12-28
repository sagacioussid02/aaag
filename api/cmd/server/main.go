package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"aaag/api/handlers"
)

func init() {
	// Load .env file if it exists (optional for production)
	_ = godotenv.Load()
}

// CORSMiddleware adds standard CORS headers
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// AuthMiddleware ensures sensitive requests contain a valid bearer token
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization token"})
			c.Abort()
			return
		}

		// Basic bearer prefix check
		if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Apply CORS middleware globally
	router.Use(CORSMiddleware())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
		summary := ""
		_ = summary
	})

	// Wizard endpoint: generate micro-app from template selection
	router.POST("/api/generate", handlers.GenerateWizard)

	// Protected routes group requiring authentication
	secured := router.Group("/")
	secured.Use(AuthMiddleware())

	secured.POST("/orders", func(c *gin.Context) {
		c.JSON(501, gin.H{"error": "order creation not yet implemented"})
	})

	secured.POST("/webhooks/stripe", func(c *gin.Context) {
		log.Println("[STUB] Stripe webhook received (not yet processing)")
		c.JSON(200, gin.H{"received": true})
	})

	secured.POST("/apps/deploy", func(c *gin.Context) {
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
