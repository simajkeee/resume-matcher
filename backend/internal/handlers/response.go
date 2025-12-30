package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

// formatValidationError returns a friendly error message
func formatValidationError(err error) string {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) {
		var messages []string
		for _, e := range errs {
			switch e.Field() {
			case "Password":
				if e.Tag() == "min" {
					messages = append(messages, "Password must be at least 8 characters long")
				} else if e.Tag() == "password_complexity" {
					messages = append(messages, "Password must contain at least one uppercase letter and one special character")
				} else {
					messages = append(messages, fmt.Sprintf("Password %s validation failed", e.Tag()))
				}
			case "Email":
				if e.Tag() == "required" {
					messages = append(messages, "Email is required")
				} else if e.Tag() == "email" {
					messages = append(messages, "Invalid email format")
				}
			default:
				messages = append(messages, fmt.Sprintf("Field '%s' failed on tag '%s'", e.Field(), e.Tag()))
			}
		}
		return strings.Join(messages, "; ")
	}
	return err.Error()
}

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// sendErrorResponse sends a JSON formatted error response
func sendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	resp := ErrorResponse{
		Code:    statusCode,
		Message: message,
	}
	json.NewEncoder(w).Encode(resp)
}

// sendSuccessResponse sends a JSON formatted success response
func sendSuccessResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Fallback error if encoding fails, though rare for valid data
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
