package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"resume-matcher/internal/handlers/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthHandler_Login_Success_Prod(t *testing.T) {
	// Setup
	os.Setenv("APP_ENV", "prod")
	refreshTTL := 48 * time.Hour
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	// Mock expectations
	expectedToken := "test-token"
	expectedRefreshToken := "test-refresh-token"
	mockAuthService.On("LoginWithRefreshNoProvider", "test@example.com", "Password123!").
		Return(expectedToken, expectedRefreshToken, nil)
	mockAuthService.On("GetRefreshTokenTTL").Return(refreshTTL)
	mockAuthService.On("SetRefreshCookie", mock.Anything, expectedRefreshToken, mock.Anything).Return()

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
	mockAuthService.AssertExpectations(t)
}

func TestAuthHandler_Login_Success_Dev(t *testing.T) {
	// Setup
	os.Setenv("APP_ENV", "dev")
	refreshTTL := 72 * time.Hour
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	// Mock expectations
	expectedToken := "test-token"
	expectedRefreshToken := "test-refresh-token"
	mockAuthService.On("LoginWithRefreshNoProvider", "test@example.com", "Password123!").
		Return(expectedToken, expectedRefreshToken, nil)
	mockAuthService.On("GetRefreshTokenTTL").Return(refreshTTL)
	mockAuthService.On("SetRefreshCookie", mock.Anything, expectedRefreshToken, mock.Anything).Return()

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

func TestAuthHandler_Login_EmptyPassword(t *testing.T) {
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	loginReq := models.LoginRequest{
		Email:    "test@example.com",
		Password: "", // empty password
	}

	body, _ := json.Marshal(loginReq)
	req, _ := http.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockAuthService.AssertExpectations(t)
}
