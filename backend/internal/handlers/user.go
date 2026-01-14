// handlers/user.go
package handlers

import (
	"encoding/json"
	"net/http"
	apiModels "resume-matcher/internal/handlers/models"
	"resume-matcher/internal/middleware"
	"resume-matcher/internal/models"
)

// UserHandler contains HTTP handlers for user-related endpoints
type UserHandler struct {
	userRepo models.UserRepository
}

// NewUserHandler creates a new user handler
func NewUserHandler(userRepo models.UserRepository) *UserHandler {
	return &UserHandler{
		userRepo: userRepo,
	}
}

// Profile returns the authenticated user's profile
func (h *UserHandler) Profile(w http.ResponseWriter, r *http.Request) {
	// Get user ID from request context (set by auth middleware)
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user from database
	user, err := h.userRepo.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Reset daily credits if needed before returning user data
	if err := h.userRepo.ResetDailyCreditsIfNeeded(userID); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Refresh user data after potential reset
	user, err = h.userRepo.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	var LastAnalysis models.LastAnalysis
	if len(user.LastAnalysisResult) > 0 && string(user.LastAnalysisResult) != "null" {
		err = json.Unmarshal(user.LastAnalysisResult, &LastAnalysis)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

	// Return user profile (excluding sensitive data)
	response := apiModels.UserResponse{
		ID:           user.ID.String(),
		Email:        user.Email,
		Username:     user.Username,
		Credits:      user.Credits,
		DailyCredits: user.DailyCredits,
		LastAnalysisResult: apiModels.LastAnalysisResponse{
			FormResume:      LastAnalysis.FormResume,
			FormJobDesc:     LastAnalysis.FormJobDescription,
			Score:           LastAnalysis.Score,
			MissingKeywords: LastAnalysis.MissingKeywords,
			AISuggestion:    LastAnalysis.AISuggestion,
			OptimizedResume: LastAnalysis.OptimizedResume,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
