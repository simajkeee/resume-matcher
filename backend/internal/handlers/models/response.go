// Package models defines the request and response structs for the API handlers.
package models

type LoginResponse struct {
	Token string `json:"token"`
}

type RegisterResponse struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// RefreshResponse contains the new access token
type RefreshResponse struct {
	Token string `json:"token"`
}

type LastAnalysisResponse struct {
	FormResume      string   `json:"form_resume"`
	FormJobDesc     string   `json:"form_job_description"`
	Score           int      `json:"score"`
	MissingKeywords []string `json:"missing_keywords"`
	AISuggestion    string   `json:"ai_suggestions"`
	OptimizedResume string   `json:"optimized_resume"`
}

// UserResponse represents the user data returned to clients
type UserResponse struct {
	ID                 string               `json:"id"`
	Email              string               `json:"email"`
	Username           string               `json:"username"`
	Credits            uint                 `json:"credits"`
	DailyCredits       uint                 `json:"daily_credits"`
	LastAnalysisResult LastAnalysisResponse `json:"last_analysis_result"`
}
