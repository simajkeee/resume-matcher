package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"resume-matcher/internal/auth"
	"resume-matcher/internal/database"
	"resume-matcher/internal/models"

	"github.com/markbates/goth/gothic"
)

func AuthHandler(w http.ResponseWriter, r *http.Request) {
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

func AuthCallbackHandler(w http.ResponseWriter, r *http.Request) {
	user, err := gothic.CompleteUserAuth(w, r)
	if err != nil {
		http.Error(w, fmt.Sprintf("Auth Failed: %v", err), http.StatusInternalServerError)
		return
	}

	// Upsert User
	var dbUser models.User
	result := database.DB.Where("email = ?", user.Email).First(&dbUser)

	if result.Error != nil {
		// Create new user
		dbUser = models.User{
			Name:       user.Name,
			Email:      user.Email,
			Provider:   user.Provider,
			ProviderID: user.UserID,
			AvatarURL:  user.AvatarURL,
		}
		if err := database.DB.Create(&dbUser).Error; err != nil {
			http.Error(w, "Failed to create user", http.StatusInternalServerError)
			return
		}
	} else {
		// Update existing user info
		dbUser.Name = user.Name
		dbUser.Provider = user.Provider
		dbUser.ProviderID = user.UserID
		dbUser.AvatarURL = user.AvatarURL
		database.DB.Save(&dbUser)
	}

	// Generate JWT
	token, err := auth.GenerateToken(dbUser.ID, dbUser.Email)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Set HttpOnly Cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   false, // Set to true if using HTTPS in production
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
	})

	// Redirect to Frontend without Token
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	redirectURL := fmt.Sprintf("%s/?login_success=true", frontendURL)
	http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
}
