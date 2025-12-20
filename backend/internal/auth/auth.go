package auth

import (
	"os"

	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

func NewAuth() {
	// For local development, assume port 8080 for callback.
	// In production, this should be configurable via env var.
	callbackURL := "http://localhost:8080/auth/google/callback"
	if url := os.Getenv("GOOGLE_CALLBACK_URL"); url != "" {
		callbackURL = url
	}

	goth.UseProviders(
		google.New(os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"), callbackURL),
	)
}
