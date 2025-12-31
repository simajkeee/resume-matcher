package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"resume-matcher/internal/auth"
	"resume-matcher/internal/database"
	"resume-matcher/internal/logger"
	"resume-matcher/internal/models"
	"time"

	"github.com/markbates/goth/gothic"
)

var provider string = "google"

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
		logger.Error(r.Context(), "google_oauth_callback_failed", err)
		http.Error(w, "Authentication failed", http.StatusInternalServerError)
		return
	}

	// Check for existing OAuth user with this provider
	dbUser, err := h.authService.GetUserByEmailAndProvider(user.Email, provider)
	username := user.Name
	if username == "" {
		username = user.Email
	}
	if err != nil {
		// No OAuth user found - check if a traditional (non-OAuth) account exists with this email
		// This prevents account takeover via OAuth email collision
		var existingUser models.User
		if checkErr := database.DB.First(&existingUser, "email = ? AND (provider IS NULL OR provider = '')", user.Email).Error; checkErr == nil {
			// A traditional account exists with this email - reject OAuth registration
			logger.Error(r.Context(), "google_oauth_email_collision", nil)
			frontendURL := os.Getenv("FRONTEND_URL")
			if frontendURL == "" {
				frontendURL = "http://localhost:3000"
			}
			redirectURL := fmt.Sprintf("%s/login?error=email_exists", frontendURL)
			http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
			return
		}

		// Create new user with OAuth placeholder (not a valid bcrypt hash)
		dbUser = &models.User{
			Username:     username,
			Email:        user.Email,
			Provider:     user.Provider,
			ProviderID:   user.UserID,
			AvatarURL:    user.AvatarURL,
			PasswordHash: auth.OAuthPasswordPlaceholder,
			IsVerified:   true,
		}
		if err := database.DB.Create(dbUser).Error; err != nil {
			logger.Error(r.Context(), "google_oauth_user_create_failed", err)
			http.Error(w, "Authentication failed", http.StatusInternalServerError)
			return
		}
	} else {
		// Update existing user info
		dbUser.Username = username
		dbUser.Provider = user.Provider
		dbUser.ProviderID = user.UserID
		dbUser.AvatarURL = user.AvatarURL
		if err := database.DB.Save(dbUser).Error; err != nil {
			logger.Error(r.Context(), "google_oauth_user_update_failed", err)
			http.Error(w, "Authentication failed", http.StatusInternalServerError)
			return
		}
	}

	accessToken, refreshToken, err := h.authService.LoginWithRefreshProvider(dbUser.Email, "", "google")
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	h.authService.SetRefreshCookie(
		w,
		refreshToken,
		time.Now().Add(h.authService.GetRefreshTokenTTL()),
	)

	h.authService.SetAccessCookie(
		w,
		accessToken,
		time.Now().Add(h.authService.GetAccessTokenTTL()),
	)

	// Determine Frontend URL
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}

	// Redirect to Frontend with oauth_success flag (no token in URL)
	redirectURL := fmt.Sprintf("%s?oauth_success=true", frontendURL)
	http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
}

func addGoogleProvider(r *http.Request) {
	q := r.URL.Query()
	q.Add("provider", provider)
	r.URL.RawQuery = q.Encode()
}
