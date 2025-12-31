package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"resume-matcher/internal/auth"
	"resume-matcher/internal/handlers/models"
	"resume-matcher/internal/logger"
)

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	// Verify CAPTCHA
	if !verifyCaptcha(w, r, req.CaptchaToken) {
		return
	}

	if err := models.Validate.Struct(req); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	if req.Password != req.ConfirmPassword {
		sendErrorResponse(w, http.StatusBadRequest, "Passwords do not match")
		return
	}

	slog.InfoContext(r.Context(), "register_attempt",
		slog.String("email", req.Email),
		slog.String("username", req.Username),
	)

	user, err := h.authService.Register(req.Email, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrEmailInUse) {
			logger.Error(r.Context(), "register_failed_email_in_use", err, slog.String("email", req.Email))
			sendErrorResponse(w, http.StatusConflict, "Email already in use")
			return
		}

		logger.Error(r.Context(), "register_failed_internal_error", err, slog.String("email", req.Email))
		sendErrorResponse(w, http.StatusInternalServerError, "Error creating user")
		return
	}

	slog.InfoContext(r.Context(), "register_success",
		slog.String("user_id", user.ID.String()),
		slog.String("email", user.Email),
	)

	response := models.RegisterResponse{
		ID:       user.ID.String(),
		Email:    user.Email,
		Username: user.Username,
	}

	sendSuccessResponse(w, response, http.StatusCreated)
}
