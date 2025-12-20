package handlers

import (
	"encoding/json"
	"net/http"

	"resume-matcher/internal/database"
	"resume-matcher/internal/middleware"
	"resume-matcher/internal/models"
)

// GetCurrentUser returns the currently authenticated user's details
func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	// UserID should be in context from AuthMiddleware
	userID, ok := r.Context().Value(middleware.UserIDKey).(uint)
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Don't send everything back? struct will marshal what has json tags.
	// basic fields are fine.
	json.NewEncoder(w).Encode(user)
}
