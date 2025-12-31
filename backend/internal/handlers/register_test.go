package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"resume-matcher/internal/handlers/models"
	internalModels "resume-matcher/internal/models"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAuthHandler_Register_Success(t *testing.T) {
	os.Setenv("CAPTCHA_SKIP_VERIFY", "true")
	defer os.Unsetenv("CAPTCHA_SKIP_VERIFY")

	// Setup
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	expectedID, _ := uuid.NewV7()
	expectedEmail := "test@example.com"
	expectedUsername := "test-username"

	registerRequest := models.RegisterRequest{
		Email:           expectedEmail,
		Username:        expectedUsername,
		Password:        "Test-Password-123!",
		ConfirmPassword: "Test-Password-123!",
		CaptchaToken:    "test-token",
	}

	body, _ := json.Marshal(registerRequest)
	req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	// Mock Expectations
	mockAuthService.On("Register", expectedEmail, expectedUsername, "Test-Password-123!").Return(&internalModels.User{
		ID:       expectedID,
		Email:    expectedEmail,
		Username: expectedUsername,
	}, nil)

	// Execute handler
	handler.Register(w, req)

	// Assertions
	assert.Equal(t, http.StatusCreated, w.Code)

	var response models.RegisterResponse
	json.NewDecoder(w.Body).Decode(&response)

	assert.Equal(t, expectedID.String(), response.ID)
	assert.Equal(t, expectedEmail, response.Email)
	assert.Equal(t, expectedUsername, response.Username)
}

func TestAuthHandler_Register_InvalidEmail(t *testing.T) {
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	loginReq := models.RegisterRequest{
		Email:           "not-an-email",
		Username:        "test-username",
		Password:        "Password123!",
		ConfirmPassword: "Password123!",
	}
	body, _ := json.Marshal(loginReq)
	req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Register(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockAuthService.AssertExpectations(t)
}

func TestAuthHandler_Register_InvalidPassword(t *testing.T) {
	mockAuthService := new(MockAuthService)
	handler := NewAuthHandler(mockAuthService)

	loginCases := [5]models.RegisterRequest{
		{
			Email:           "test@example.com",
			Username:        "test-username",
			Password:        "12345678", // no capital letter and special symbol
			ConfirmPassword: "12345678",
		},
		{
			Email:           "test@example.com",
			Username:        "test-username",
			Password:        "123", // too short
			ConfirmPassword: "123",
		},
		{
			Email:           "test@example.com",
			Username:        "test-username",
			Password:        "1234567#", // no capital letter
			ConfirmPassword: "1234567#",
		},
		{
			Email:           "test@example.com",
			Username:        "test-username",
			Password:        "1234567A", // no special symbol
			ConfirmPassword: "1234567A",
		},
		{
			Email:           "test@example.com",
			Username:        "test-username",
			Password:        "1234567A!!", // passwords don't match
			ConfirmPassword: "1234567A!!2",
		},
	}

	for _, loginCase := range loginCases {
		body, _ := json.Marshal(loginCase)
		req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		handler.Register(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockAuthService.AssertExpectations(t)
	}
}
