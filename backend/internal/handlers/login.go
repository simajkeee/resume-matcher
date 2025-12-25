package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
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

	// Clear the refresh token cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   os.Getenv("APP_ENV") == "prod",
		SameSite: http.SameSiteLaxMode,
	})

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
		sendErrorResponse(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Get refresh token expiry from env
	expiryStr := os.Getenv("REFRESH_TOKEN_EXPIRY")
	expiryDuration := 24 * time.Hour
	if expiryStr != "" {
		if d, err := time.ParseDuration(expiryStr); err == nil {
			expiryDuration = d
		}
	}

	accessToken, refreshToken, err := h.authService.LoginWithRefresh(req.Email, req.Password, expiryDuration)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			sendErrorResponse(w, http.StatusUnauthorized, "Invalid credentials")
		} else {
			sendErrorResponse(w, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		Expires:  time.Now().Add(expiryDuration),
		HttpOnly: true,
		Secure:   os.Getenv("APP_ENV") == "prod",
		SameSite: http.SameSiteLaxMode,
	})

	response := models.LoginResponse{
		Token: accessToken,
	}
	sendSuccessResponse(w, response, http.StatusOK)
}
