package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/webhook"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestStripeWebhook_MissingHeader(t *testing.T) {
	h := &Handler{}
	router := gin.New()
	router.POST("/webhook", h.StripeWebhook)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer([]byte(`{"id":"evt_test"}`hash)))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for missing signature header, got %d", rec.Code)
	}
}

func TestStripeWebhook_MissingSecret(t *testing.T) {
	os.Unsetenv("STRIPE_WEBHOOK_SECRET")
	h := &Handler{}
	router := gin.New()
	router.POST("/webhook", h.StripeWebhook)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer([]byte(`{"id":"evt_test"}`hash)))
	req.Header.Set("Stripe-Signature", "t=123,v1=abc")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500 when webhook secret is missing, got %d", rec.Code)
	}
}

func TestStripeWebhook_InvalidSignature(t *testing.T) {
	os.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_test_secret")
	defer os.Unsetenv("STRIPE_WEBHOOK_SECRET")

	h := &Handler{}
	router := gin.New()
	router.POST("/webhook", h.StripeWebhook)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer([]byte(`{"id":"evt_test"}`hash)))
	req.Header.Set("Stripe-Signature", "t=123,v1=invalidsig")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for invalid signature, got %d", rec.Code)
	}
}
