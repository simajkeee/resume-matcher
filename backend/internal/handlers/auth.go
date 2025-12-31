package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"resume-matcher/internal/auth"
	"resume-matcher/internal/handlers/models"
	"resume-matcher/internal/logger"
	"resume-matcher/internal/middleware"
)

// AuthHandler contains HTTP handlers for authentication
type AuthHandler struct {
	authService     auth.Service
	loginLockout    *middleware.LoginLockout
	ipLoginLockout  *middleware.LoginLockout
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService auth.Service) *AuthHandler {
	return &AuthHandler{
		authService:    authService,
		loginLockout:   middleware.NewLoginLockout(),
		ipLoginLockout: middleware.NewLoginLockout(),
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
		logger.Error(r.Context(), "email_verification_failed", err)
		if errors.Is(err, auth.ErrInvalidToken) {
			sendErrorResponse(w, http.StatusBadRequest, "Invalid verification token")
		} else if errors.Is(err, auth.ErrExpiredToken) {
			sendErrorResponse(w, http.StatusBadRequest, "Verification token has expired")
		} else {
			sendErrorResponse(w, http.StatusInternalServerError, "Email verification failed")
		}
		return
	}

	slog.InfoContext(r.Context(), "email_verified_success")
	sendSuccessResponse(w, map[string]string{"message": "Email verified successfully"}, http.StatusOK)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		logger.Error(r.Context(), "refresh_token_missing", err)
		sendErrorResponse(w, http.StatusUnauthorized, "Refresh token required")
		return
	}

	token, err := h.authService.RefreshAccessToken(cookie.Value)
	if err != nil {
		logger.Error(r.Context(), "token_refresh_failed", err)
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
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.Email == "" {
		sendErrorResponse(w, http.StatusBadRequest, "Email is required")
		return
	}

	slog.InfoContext(r.Context(), "resend_verification_requested", slog.String("email", req.Email))

	if err := h.authService.ResendVerification(req.Email); err != nil {
		logger.Error(r.Context(), "resend_verification_failed", err, slog.String("email", req.Email))
		// For security, do not reveal if user exists
		if err.Error() == "email already verified" {
			sendErrorResponse(w, http.StatusConflict, "Email already verified")
			return
		}
	}

	sendSuccessResponse(w, map[string]string{"message": "Verification email sent if account exists"}, http.StatusOK)
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req models.ForgotPasswordRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	// Verify CAPTCHA
	if !verifyCaptcha(w, r, req.CaptchaToken) {
		return
	}

	if req.Email == "" {
		sendErrorResponse(w, http.StatusBadRequest, "Email is required")
		return
	}

	slog.InfoContext(r.Context(), "forgot_password_requested", slog.String("email", req.Email))

	if err := h.authService.ForgotPassword(req.Email); err != nil {
		logger.Error(r.Context(), "forgot_password_failed", err, slog.String("email", req.Email))
		// Continue to send success to prevent enumeration
	}

	sendSuccessResponse(w, map[string]string{"message": "If an account with that email exists, we have sent a password reset link."}, http.StatusOK)
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req models.ResetPasswordRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	if err := models.Validate.Struct(req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Password must be at least 8 characters with one uppercase letter and one special character")
		return
	}

	if err := h.authService.ResetPassword(req.Token, req.Password); err != nil {
		logger.Error(r.Context(), "reset_password_failed", err)
		if errors.Is(err, auth.ErrInvalidToken) || errors.Is(err, auth.ErrExpiredToken) {
			sendErrorResponse(w, http.StatusBadRequest, "Invalid or expired token")
		} else {
			sendErrorResponse(w, http.StatusInternalServerError, "Failed to reset password")
		}
		return
	}

	slog.InfoContext(r.Context(), "reset_password_success")
	sendSuccessResponse(w, map[string]string{"message": "Password updated successfully"}, http.StatusOK)
}
