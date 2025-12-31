package handlers

import (
	"encoding/json"
	"net/http"

	"resume-matcher/internal/handlers/models"
	"resume-matcher/pkg/captcha"
)

// decodeAndValidate decodes JSON request body and validates it.
// Returns true if successful, false if error (error response already sent).
func decodeAndValidate(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return false
	}

	if err := models.Validate.Struct(v); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, formatValidationError(err))
		return false
	}

	return true
}

// decodeJSON decodes JSON request body without validation.
// Returns true if successful, false if error (error response already sent).
func decodeJSON(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return false
	}
	return true
}

// verifyCaptcha validates the CAPTCHA token from the request.
// Returns true if valid, false if invalid (error response already sent).
func verifyCaptcha(w http.ResponseWriter, r *http.Request, captchaToken string) bool {
	if err := captcha.VerifyToken(r.Context(), captchaToken, getIP(r)); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Captcha verification failed")
		return false
	}
	return true
}
