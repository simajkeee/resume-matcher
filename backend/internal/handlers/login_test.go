package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"resume-matcher/internal/handlers/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAuthHandler_Login_Success(t *testing.T) {
	// Setup
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	// Mock expectations
	expectedToken := "test-token"
	expectedRefreshToken := "test-refresh-token"
	mockAuthService.On("LoginWithRefresh", "test@example.com", "Password123!", 24*time.Hour).Return(expectedToken, expectedRefreshToken, nil)

	// Request
	loginReq := models.LoginRequest{
		Email:    "test@example.com",
		Password: "Password123!",
	}
	body, _ := json.Marshal(loginReq)
	req, _ := http.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	// Execute
	handler.Login(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response models.LoginResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, expectedToken, response.Token)
	assert.Equal(t, expectedRefreshToken, response.RefreshToken)
	mockAuthService.AssertExpectations(t)
}

func TestAuthHandler_Login_InvalidEmail(t *testing.T) {
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	loginReq := models.LoginRequest{
		Email:    "not-an-email",
		Password: "Password123!",
	}
	body, _ := json.Marshal(loginReq)
	req, _ := http.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockAuthService.AssertExpectations(t)
}

func TestAuthHandler_Login_InvalidPassword(t *testing.T) {
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	loginCases := [4]models.LoginRequest{
		{
			Email:    "test@example.com",
			Password: "12345678", // no capital letter and special symbol
		},
		{
			Email:    "test@example.com",
			Password: "123", // too short
		},
		{
			Email:    "test@example.com",
			Password: "1234567#", // no capital letter
		},
		{
			Email:    "test@example.com",
			Password: "1234567A", // no special symbol
		},
	}

	for _, loginCase := range loginCases {
		body, _ := json.Marshal(loginCase)
		req, _ := http.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		handler.Login(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockAuthService.AssertExpectations(t)
	}
}
