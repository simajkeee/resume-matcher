package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"resume-matcher/internal/handlers/models"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAuthHandler_ForgotPassword_Success(t *testing.T) {
	os.Setenv("CAPTCHA_SKIP_VERIFY", "true")
	defer os.Unsetenv("CAPTCHA_SKIP_VERIFY")

	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	email := "test@example.com"
	reqBody := models.ForgotPasswordRequest{Email: email, CaptchaToken: "test-token"}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/auth/forgot-password", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	mockAuthService.On("ForgotPassword", email).Return(nil)

	handler.ForgotPassword(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)
	assert.Contains(t, response["message"], "If an account with that email exists")

	mockAuthService.AssertExpectations(t)
}

func TestAuthHandler_ForgotPassword_InvalidPayload(t *testing.T) {
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	req, _ := http.NewRequest("POST", "/api/auth/forgot-password", bytes.NewBuffer([]byte("invalid-json")))
	w := httptest.NewRecorder()

	handler.ForgotPassword(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockAuthService.AssertNotCalled(t, "ForgotPassword")
}

func TestAuthHandler_ForgotPassword_EmptyEmail(t *testing.T) {
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	reqBody := map[string]string{"email": ""}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/auth/forgot-password", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.ForgotPassword(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockAuthService.AssertNotCalled(t, "ForgotPassword")
}

func TestAuthHandler_ForgotPassword_ServiceError(t *testing.T) {
	// Even if service returns error (e.g. user not found or mail failed),
	// we should return 200 OK to prevent enumeration, as implemented.
	os.Setenv("CAPTCHA_SKIP_VERIFY", "true")
	defer os.Unsetenv("CAPTCHA_SKIP_VERIFY")

	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	email := "notfound@example.com"
	reqBody := models.ForgotPasswordRequest{Email: email, CaptchaToken: "test-token"}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/auth/forgot-password", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	// Mocking an error from service
	mockAuthService.On("ForgotPassword", email).Return(errors.New("user not found"))

	handler.ForgotPassword(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)
	assert.Contains(t, response["message"], "If an account with that email exists")

	mockAuthService.AssertExpectations(t)
}
