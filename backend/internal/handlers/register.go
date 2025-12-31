package handlers

import (
	"errors"
	"net/http"
	"resume-matcher/internal/auth"
	"resume-matcher/internal/handlers/models"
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

	user, err := h.authService.Register(req.Email, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrEmailInUse) {
			sendErrorResponse(w, http.StatusConflict, "Email already in use")
			return
		}

		sendErrorResponse(w, http.StatusInternalServerError, "Error creating user")
		return
	}

	response := models.RegisterResponse{
		ID:       user.ID.String(),
		Email:    user.Email,
		Username: user.Username,
	}

	sendSuccessResponse(w, response, http.StatusCreated)
}
