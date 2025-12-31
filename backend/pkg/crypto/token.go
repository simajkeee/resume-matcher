package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// GenerateSecureToken generates a cryptographically secure random token.
// Returns a hex-encoded string of the specified byte length.
func GenerateSecureToken(byteLength int) (string, error) {
	tokenBytes := make([]byte, byteLength)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(tokenBytes), nil
}

// IsTokenExpired checks if a token with the given expiration time has expired.
func IsTokenExpired(expiresAt time.Time) bool {
	return time.Now().After(expiresAt)
}
