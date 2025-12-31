package auth

import (
	"golang.org/x/crypto/bcrypt"
)

// OAuthPasswordPlaceholder is used for OAuth users who don't have a password.
// This value cannot be verified by bcrypt since it's not a valid bcrypt hash.
const OAuthPasswordPlaceholder = "OAUTH_NO_PASSWORD"

// dummyHash is a pre-computed bcrypt hash used for timing attack prevention.
// When a user doesn't exist, we still run bcrypt.CompareHashAndPassword
// against this dummy hash to make the response time consistent.
var dummyHash = "$2a$10$dummyHashForTimingAttackPreventionXXXXXXXXXXXXXXXXXX"

func init() {
	// Generate a real dummy hash at startup
	hash, err := bcrypt.GenerateFromPassword([]byte("dummy_password_for_timing"), bcrypt.DefaultCost)
	if err == nil {
		dummyHash = string(hash)
	}
}

// DummyPasswordCheck performs a bcrypt comparison to prevent timing attacks.
// Call this when user is not found to maintain consistent response times.
func DummyPasswordCheck(password string) {
	_ = bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(password))
}

// HashPassword creates a bcrypt hash from a plain-text password
func HashPassword(password string) (string, error) {
	// The cost determines how computationally expensive the hash is
	// Higher is more secure but slower (default is 10)
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// VerifyPassword checks if the provided password matches the stored hash
func VerifyPassword(hashedPassword, providedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(providedPassword))
}
