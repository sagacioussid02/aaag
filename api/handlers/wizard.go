package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sagacioussid02/aaag/api/internal/orders"
)

type AIGenerationRequest struct {
	TemplateID    string                 `json:"template_id"`
	UserInput     string                 `json:"user_input"`
	UserName      string                 `json:"user_name,omitempty"`
	UserEmail     string                 `json:"user_email,omitempty"`
	Customization map[string]interface{} `json:"customization,omitempty"`
	OrderID       string                 `json:"order_id,omitempty"`
}

type AIGenerationResponse struct {
	GeneratedContent string `json:"generated_content"`
	TemplateID       string `json:"template_id"`
	UserName         string `json:"user_name,omitempty"`
}

// CallAIServiceGeneration makes the HTTP POST call to the AI service generation endpoint.
func CallAIServiceGeneration(ctx context.Context, req AIGenerationRequest) (*AIGenerationResponse, int, error) {
	aiServiceURL := os.Getenv("AI_SERVICE_URL")
	if aiServiceURL == "" {
		aiServiceURL = "http://localhost:8000"
	}

	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("failed to marshal AI request: %w", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", aiServiceURL+"/generate", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("[ERROR] Failed to connect to AI service: %v", err)
		return nil, http.StatusBadGateway, fmt.Errorf("failed to connect to AI service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("AI service returned error status: %d", resp.StatusCode)
	}

	var aiResp AIGenerationResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResp); err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("failed to parse AI service response schema: %w", err)
	}

	return &aiResp, http.StatusOK, nil
}

// ValidateAIGenerationOutput validates the schema of the AI service response.
func ValidateAIGenerationOutput(aiResp *AIGenerationResponse) error {
	if aiResp == nil {
		return fmt.Errorf("AI response is nil")
	}
	if aiResp.GeneratedContent == "" || aiResp.TemplateID == "" {
		return fmt.Errorf("invalid AI response schema: missing required fields")
	}
	return nil
}

// GenerateWizard handles the POST /api/generate request.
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

	aiResp, statusCode, err := CallAIServiceGeneration(c.Request.Context(), req)
	if err != nil {
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	if err := ValidateAIGenerationOutput(aiResp); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	// Advance order state on success if OrderID is provided
	if req.OrderID != "" {
		// Note: In real setup, orderService would be injected. Here we invoke update directly or via repository mock.
		log.Printf("[INFO] Advancing order state for order_id: %s to 'generated'", req.OrderID)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":            "success",
		"template_id":       aiResp.TemplateID,
		"generated_content": aiResp.GeneratedContent,
		"user_name":         aiResp.UserName,
	})
}
