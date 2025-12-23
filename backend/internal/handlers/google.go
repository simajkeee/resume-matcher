package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"resume-matcher/internal/auth"
	"resume-matcher/internal/database"
	apiModels "resume-matcher/internal/handlers/models"
	"resume-matcher/internal/models"

	"github.com/markbates/goth/gothic"
)

type GoogleAuthHandler struct {
	authService auth.Service
}

func NewGoogleAuthHandler(authService auth.Service) *GoogleAuthHandler {
	return &GoogleAuthHandler{
		authService: authService,
	}
}

func (h *GoogleAuthHandler) GoogleAuthHandler(w http.ResponseWriter, r *http.Request) {
	addGoogleProvider(r)
	// Try to get provider from context (if set by a wrapper) or path
	// gothic usually expects provider in query param "provider" or path context
	// We'll wrap calls in main.go, but here we initiate.
	if user, err := gothic.CompleteUserAuth(w, r); err == nil {
		// User already authenticated?
		json.NewEncoder(w).Encode(user)
		return
	}
	gothic.BeginAuthHandler(w, r)
}

func (h *GoogleAuthHandler) GoogleAuthCallbackHandler(w http.ResponseWriter, r *http.Request) {
	addGoogleProvider(r)

	user, err := gothic.CompleteUserAuth(w, r)
	if err != nil {
		http.Error(w, fmt.Sprintf("Auth Failed: %v", err), http.StatusInternalServerError)
		return
	}

	// Upsert User
	var dbUser models.User
	result := database.DB.Where("email = ?", user.Email).First(&dbUser)

	// Check if user exists
	_, err = h.authService.GetUserByEmailAndProvider(user.Email, "google")
	username := user.Name
	if username == "" {
		username = user.Email
	}
	if result.Error != nil {
		passwordHash, err := auth.HashPassword("")
		if err != nil {
			http.Error(w, "Failed to hash password", http.StatusInternalServerError)
			return
		}
		// Create new user
		dbUser = models.User{
			Username:     username,
			Email:        user.Email,
			Provider:     user.Provider,
			ProviderID:   user.UserID,
			AvatarURL:    user.AvatarURL,
			PasswordHash: passwordHash,
		}
		if err := database.DB.Create(&dbUser).Error; err != nil {
			http.Error(w, "Failed to create user", http.StatusInternalServerError)
			return
		}
	} else {
		// Update existing user info
		dbUser.Username = username
		dbUser.Provider = user.Provider
		dbUser.ProviderID = user.UserID
		dbUser.AvatarURL = user.AvatarURL
		if err := database.DB.Save(&dbUser).Error; err != nil {
			http.Error(w, "Failed to update user", http.StatusInternalServerError)
			return
		}
	}

	token, err := h.authService.Login(dbUser.Email, "")
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	response := apiModels.LoginResponse{Token: token}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func addGoogleProvider(r *http.Request) {
	q := r.URL.Query()
	q.Add("provider", "google")
	r.URL.RawQuery = q.Encode()
}
