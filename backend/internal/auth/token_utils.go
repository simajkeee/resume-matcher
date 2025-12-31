package auth

import (
	"resume-matcher/pkg/crypto"
	"time"
)

// GenerateSecureToken generates a cryptographically secure random token.
// Returns a hex-encoded string of the specified byte length.
func GenerateSecureToken(byteLength int) (string, error) {
	return crypto.GenerateSecureToken(byteLength)
}

// IsTokenExpired checks if a token with the given expiration time has expired.
func IsTokenExpired(expiresAt time.Time) bool {
	return crypto.IsTokenExpired(expiresAt)
}
