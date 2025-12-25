package handlers

import (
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
		sendErrorResponse(w, http.StatusBadRequest, "Missing verification token")
		return
	}

	if err := h.authService.VerifyEmail(token); err != nil {
		if errors.Is(err, auth.ErrInvalidToken) {
			sendErrorResponse(w, http.StatusBadRequest, "Invalid verification token")
		} else if errors.Is(err, auth.ErrExpiredToken) {
			sendErrorResponse(w, http.StatusBadRequest, "Verification token has expired")
		} else {
			sendErrorResponse(w, http.StatusInternalServerError, "Email verification failed")
		}
		return
	}

	sendSuccessResponse(w, map[string]string{"message": "Email verified successfully"}, http.StatusOK)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		sendErrorResponse(w, http.StatusUnauthorized, "Refresh token required")
		return
	}

	token, err := h.authService.RefreshAccessToken(cookie.Value)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidToken) || errors.Is(err, auth.ErrExpiredToken) {
			sendErrorResponse(w, http.StatusUnauthorized, "Invalid or expired refresh token")
		} else {
			sendErrorResponse(w, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	response := models.RefreshResponse{Token: token}
	sendSuccessResponse(w, response, http.StatusOK)
}
