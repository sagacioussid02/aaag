package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type AIGenerationRequest struct {
	TemplateID    string                 `json:"template_id"`
	UserInput     string                 `json:"user_input"`
	UserName      string                 `json:"user_name,omitempty"`
	UserEmail     string                 `json:"user_email,omitempty"`
	Customization map[string]interface{} `json:"customization,omitempty"`
}

type AIGenerationResponse struct {
	GeneratedContent string `json:"generated_content"`
	TemplateID       string `json:"template_id"`
	UserName         string `json:"user_name,omitempty"`
}

// GenerateWizard handles the POST /api/generate request.
// This is the core integration endpoint for the end-to-end wizard flow:
// 1. User selects a template in the platform/ wizard UI
// 2. Request is sent to this endpoint with template selection and AI generation params
// 3. AI service generates personalized content
// 4. Template is deployed to Vercel
// 5. Live micro-app link is returned to the user
func GenerateWizard(c *gin.Context) {
	log.Println("[INFO] GenerateWizard endpoint called - initiating AI service call")

	var req AIGenerationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request payload",
			"details": err.Error(),
		})
		return
	}

	if req.TemplateID == "" {
		req.TemplateID = "template_1"
	}
	if req.UserInput == "" {
		req.UserInput = "Default user input from wizard"
	}

	aiServiceURL := os.Getenv("AI_SERVICE_URL")
	if aiServiceURL == "" {
		aiServiceURL = "http://localhost:8000"
	}

	bodyBytes, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal AI request"})
		return
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(aiServiceURL+"/generate", "application/json", bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Printf("[ERROR] Failed to connect to AI service: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to connect to AI service"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(resp.StatusCode, gin.H{"error": "AI service returned error status", "status_code": resp.StatusCode})
		return
	}

	var aiResp AIGenerationResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResp); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to parse AI service response schema"})
		return
	}

	if aiResp.GeneratedContent == "" || aiResp.TemplateID == "" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Invalid AI response schema: missing required fields"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":            "success",
		"template_id":       aiResp.TemplateID,
		"generated_content": aiResp.GeneratedContent,
		"user_name":         aiResp.UserName,
	})
}
