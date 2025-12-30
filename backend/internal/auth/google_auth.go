package auth

import (
	"os"

	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

var googleAuthInstance *GoogleAuthService

type GoogleAuthService struct{}

func (s *GoogleAuthService) newAuth() {
	// For local development, assume port 8080 for callback.
	// In production, this should be configurable via env var.
	callbackURL := "http://localhost:8080/api/auth/google/callback"
	if url := os.Getenv("GOOGLE_CALLBACK_URL"); url != "" {
		callbackURL = url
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
