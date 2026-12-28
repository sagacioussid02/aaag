package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupTestRouter() *gin.Engine {
	router := gin.Default()
	router.Use(CORSMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	secured := router.Group("/")
	secured.Use(AuthMiddleware())

	secured.POST("/orders", func(c *gin.Context) {
		c.JSON(501, gin.H{"error": "order creation not yet implemented"})
	})

	secured.POST("/webhooks/stripe", func(c *gin.Context) {
		c.JSON(200, gin.H{"received": true})
	})

	secured.POST("/apps/deploy", func(c *gin.Context) {
		c.JSON(501, gin.H{"error": "app deployment not yet implemented"})
	})

	return router
}

func TestServerStartupRoutes(t *testing.T) {
	router := setupTestRouter()

	// Test health endpoint
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
}

func TestAuthMiddleware(t *testing.T) {
	router := setupTestRouter()

	// Test protected endpoint without auth header
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/orders", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// Test protected endpoint with invalid auth format
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/orders", nil)
	req.Header.Set("Authorization", "InvalidToken")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// Test protected endpoint with valid bearer token
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/orders", nil)
	req.Header.Set("Authorization", "Bearer test-token-123")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotImplemented, w.Code)
}
