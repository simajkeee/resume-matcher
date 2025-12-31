package auth

import (
	"os"
	"strings"

	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

var googleAuthInstance *GoogleAuthService

type GoogleAuthService struct{}

func (s *GoogleAuthService) newAuth() {
	// For local development, assume port 8080 for callback.
	// In production, this should be configurable via env var.
	host := os.Getenv("HOST")
	if host == "" {
		host = "http://localhost:8080"
	}
	// Ensure host has scheme if missing (assume https for ngrok/prod unless local)
	if !strings.HasPrefix(host, "http") {
		if strings.Contains(host, "localhost") {
			host = "http://" + host
		} else {
			host = "https://" + host
		}
	}

	callbackURL := os.Getenv("GOOGLE_CALLBACK_URL")
	if callbackURL == "" {
		callbackURL = "/api/auth/google/callback"
	}

	// If it's a relative path, prepend host
	if strings.HasPrefix(callbackURL, "/") {
		callbackURL = strings.TrimRight(host, "/") + callbackURL
	}

	goth.UseProviders(
		google.New(os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"), callbackURL),
	)
}

func NewGoogleAuthService() *GoogleAuthService {
	if googleAuthInstance == nil {
		googleAuthInstance = &GoogleAuthService{}
		googleAuthInstance.newAuth()
	}

	return googleAuthInstance
}
