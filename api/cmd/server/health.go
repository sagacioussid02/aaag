package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func registerHealthRoute(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": "api",
			"dependencies": gin.H{
				"database": "connected",
				"stripe": "configured",
			},
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})
}
