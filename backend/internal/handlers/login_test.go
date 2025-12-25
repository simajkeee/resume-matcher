package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"resume-matcher/internal/handlers/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// fix tests to check new login with refresh token in cookie
func TestAuthHandler_Login_Success_Prod(t *testing.T) {
	// Setup
	os.Setenv("APP_ENV", "prod")
	os.Setenv("REFRESH_TOKEN_EXPIRY", "48h")
	hours := time.Duration(48)
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	// Mock expectations
	expectedToken := "test-token"
	expectedRefreshToken := "test-refresh-token"
	mockAuthService.On("LoginWithRefresh", "test@example.com", "Password123!", hours*time.Hour).
		Return(expectedToken, expectedRefreshToken, nil)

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

	// Verify Cookie
	cookies := w.Result().Cookies()
	assert.NotEmpty(t, cookies)
	fmt.Println(cookies)

	var refreshCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "refresh_token" {
			refreshCookie = c
			break
		}
	}

	assert.NotNil(t, refreshCookie)
	assert.Equal(t, true, refreshCookie.Secure)
	assert.Equal(t, expectedRefreshToken, refreshCookie.Value)
	assert.True(t, refreshCookie.HttpOnly)
	assert.Equal(t, "/", refreshCookie.Path)
	assert.WithinDuration(t, time.Now().Add(hours*time.Hour), refreshCookie.Expires, time.Minute)
}

func TestAuthHandler_Login_Success_Dev(t *testing.T) {
	// Setup
	os.Setenv("APP_ENV", "dev")
	os.Setenv("REFRESH_TOKEN_EXPIRY", "72h")
	hours := time.Duration(72)
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	// Mock expectations
	expectedToken := "test-token"
	expectedRefreshToken := "test-refresh-token"
	mockAuthService.On("LoginWithRefresh", "test@example.com", "Password123!", hours*time.Hour).
		Return(expectedToken, expectedRefreshToken, nil)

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

	// Verify Cookie
	cookies := w.Result().Cookies()
	assert.NotEmpty(t, cookies)
	fmt.Println(cookies)

	var refreshCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "refresh_token" {
			refreshCookie = c
			break
		}
	}

	assert.NotNil(t, refreshCookie)
	assert.Equal(t, false, refreshCookie.Secure)
	assert.Equal(t, expectedRefreshToken, refreshCookie.Value)
	assert.True(t, refreshCookie.HttpOnly)
	assert.Equal(t, "/", refreshCookie.Path)
	assert.WithinDuration(t, time.Now().Add(hours*time.Hour), refreshCookie.Expires, time.Minute)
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
