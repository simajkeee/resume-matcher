package handlers

import (
	"encoding/json"
	"errors" // Added for fmt.Sprintf
	"net/http"
	"resume-matcher/internal/auth"
	"resume-matcher/internal/handlers/models"
)

// AuthHandler contains HTTP handlers for authentication
type AuthHandler struct {
	authService auth.Service
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService auth.Service) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// VerifyEmail handles email verification
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "Missing verification token", http.StatusBadRequest)
		return
	}

	if err := h.authService.VerifyEmail(token); err != nil { // Changed h.service to h.authService
		if errors.Is(err, auth.ErrInvalidToken) { // Used errors.Is for consistency
			http.Error(w, "Invalid token", http.StatusBadRequest)
		} else if errors.Is(err, auth.ErrExpiredToken) { // Used errors.Is for consistency
			http.Error(w, "Token expired", http.StatusBadRequest)
		} else {
			http.Error(w, "Verification failed", http.StatusInternalServerError)
		}
		return
	}

	sendJSONResponse(w, map[string]string{"message": "Email verified successfully"}, http.StatusOK)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		http.Error(w, "Refresh token required", http.StatusUnauthorized)
		return
	}

	token, err := h.authService.RefreshAccessToken(cookie.Value)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidToken) || errors.Is(err, auth.ErrExpiredToken) {
			http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	response := models.RefreshResponse{Token: token}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// sendJSONResponse is a helper function to send JSON responses
func sendJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
