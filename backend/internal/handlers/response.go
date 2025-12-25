package handlers

import (
	"encoding/json"
	"net/http"
)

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
