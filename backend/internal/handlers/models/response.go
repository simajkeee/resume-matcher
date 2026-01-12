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

// UserResponse represents the user data returned to clients
type UserResponse struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Username     string `json:"username"`
	Credits      uint   `json:"credits"`
	DailyCredits uint   `json:"daily_credits"`
}
