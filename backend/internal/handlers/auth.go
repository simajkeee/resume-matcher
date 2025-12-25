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

func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.Email == "" {
		sendErrorResponse(w, http.StatusBadRequest, "Email is required")
		return
	}

	if err := h.authService.ResendVerification(req.Email); err != nil {
		// For security, don't reveal if user exists or not, generally.
		// But if it's "email already verified", maybe we should say?
		// For now, let's just log it and say success to prevent enumeration,
		// OR say "If account exists, email sent".
		// But to match typical user friendly flows:
		if err.Error() == "email already verified" {
			sendErrorResponse(w, http.StatusConflict, "Email already verified")
			return
		}
		// Otherwise, assume success for security or return generic error
		// Let's return success for now to avoid enumeration unless critical
		// or if we want to be friendly for this project:
		// Send success even if user not found (standard security practice)
	}

	sendSuccessResponse(w, map[string]string{"message": "Verification email sent if account exists"}, http.StatusOK)
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.Email == "" {
		sendErrorResponse(w, http.StatusBadRequest, "Email is required")
		return
	}

	if err := h.authService.ForgotPassword(req.Email); err != nil {
		// Log error?
		// Ensure standard response even on failure to prevent enumeration if desired
		// For MVP, if it's "user not found", we might return success message anyway.
		// If "failed to send email", maybe 500.
		// Let's mimic ResendVerification behavior or standard security.
		// Standard: Always 200 "If account exists..."
	}

	sendSuccessResponse(w, map[string]string{"message": "If an account with that email exists, we have sent a password reset link."}, http.StatusOK)
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.Token == "" || req.Password == "" {
		sendErrorResponse(w, http.StatusBadRequest, "Token and password are required")
		return
	}

	if err := h.authService.ResetPassword(req.Token, req.Password); err != nil {
		if errors.Is(err, auth.ErrInvalidToken) || errors.Is(err, auth.ErrExpiredToken) {
			sendErrorResponse(w, http.StatusBadRequest, "Invalid or expired token")
		} else {
			sendErrorResponse(w, http.StatusInternalServerError, "Failed to reset password")
		}
		return
	}

	sendSuccessResponse(w, map[string]string{"message": "Password updated successfully"}, http.StatusOK)
}
