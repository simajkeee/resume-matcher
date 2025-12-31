package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"resume-matcher/internal/auth"
	"resume-matcher/internal/handlers/models"
	"time"
)

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Get refresh token from cookie
	cookie, err := r.Cookie("refresh_token")
	if err == nil {
		// Revoke refresh token
		_ = h.authService.RevokeRefreshToken(cookie.Value)
	}

	h.authService.SetRefreshCookie(
		w,
		"",
		time.Unix(0, 0),
	)

	w.WriteHeader(http.StatusOK)
	sendSuccessResponse(w, map[string]string{"message": "Logged out successfully"}, http.StatusOK)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := models.Validate.Struct(req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, formatValidationError(err))
		return
	}

	// Check if account is locked out
	if h.loginLockout.IsLocked(req.Email) {
		sendErrorResponse(w, http.StatusTooManyRequests, "Account temporarily locked due to too many failed attempts. Please try again later.")
		return
	}

	accessToken, refreshToken, err := h.authService.LoginWithRefreshNoProvider(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			// Record failed attempt
			locked := h.loginLockout.RecordFailure(req.Email)
			if locked {
				sendErrorResponse(w, http.StatusTooManyRequests, "Account temporarily locked due to too many failed attempts. Please try again later.")
			} else {
				remaining := h.loginLockout.GetRemainingAttempts(req.Email)
				if remaining <= 2 {
					sendErrorResponse(w, http.StatusUnauthorized, fmt.Sprintf("Invalid credentials. Warning: %d attempts remaining before lockout.", remaining))
				} else {
					sendErrorResponse(w, http.StatusUnauthorized, "Invalid credentials")
				}
			}
		} else {
			sendErrorResponse(w, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	// Clear failed attempts on successful login
	h.loginLockout.RecordSuccess(req.Email)

	h.authService.SetRefreshCookie(
		w,
		refreshToken,
		time.Now().Add(h.authService.GetRefreshTokenTTL()),
	)

	response := models.LoginResponse{
		Token: accessToken,
	}
	sendSuccessResponse(w, response, http.StatusOK)
}
