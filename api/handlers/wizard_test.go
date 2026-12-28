package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGenerateWizardRouteExists(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/generate", GenerateWizard)

	req, err := http.NewRequest("POST", "/api/generate", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code == http.StatusNotFound {
		t.Errorf("GenerateWizard route not found (404). Route may have been removed.")
	}
}

func TestWizardGenerationHandoff(t *testing.T) {
	// Mock AI service server
	AIHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(AIGenerationResponse{
			GeneratedContent: "Mocked generated content for test",
			TemplateID:       "template_1",
			UserName:         "Test User",
		})
	})

	mockServer := httptest.NewServer(AIHandler)
	defer mockServer.Close()

	// Set AI_SERVICE_URL to mock server
	t.Setenv("AI_SERVICE_URL", mockServer.URL)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/generate", GenerateWizard)

	payload := `{"template_id":"template_1","user_input":"Hello AI","user_name":"Test User"}`
	req, err := http.NewRequest("POST", "/api/generate", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp);
		err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if resp["status"] != "success" {
		t.Errorf("Expected status success, got %v", resp["status"])
	}
}
