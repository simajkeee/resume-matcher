package auth

import (
	"os"
	"testing"
	"time"

	"resume-matcher/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAuthService_ValidateToken(t *testing.T) {
	// Setup - secrets must be at least 32 characters
	secret := "test-secret-that-is-at-least-32-characters-long"
	wrongSecret := "wrong-secret-that-is-at-least-32-characters"
	ttl := time.Minute * 15

	os.Setenv("JWT_SECRET", secret)
	defer os.Unsetenv("JWT_SECRET")

	// We don't need real repos for ValidateToken, so passing nil is fine if we construct it carefully
	// or we can use mocks if strictly needed, but ValidateToken only uses jwtSecret.
	// Let's rely on NewAuthService but pass nil for repos.
	service := NewAuthService(nil, nil, nil, nil, nil)

	t.Run("Valid Token", func(t *testing.T) {
		userID := uuid.New()
		user := &models.User{
			ID:       userID,
			Username: "testuser",
			Email:    "test@example.com",
		}

		// We can't access generateAccessToken directly since it's private (lower case),
		// but we can manually generate a valid token string to test ValidateToken against it.
		// Or we can rely on Login/LoginWithRefresh if we mocked the repos.
		// Constructing manually is better to isolate ValidateToken logic.

		expirationTime := time.Now().Add(ttl)
		claims := jwt.MapClaims{
			"sub":      user.ID.String(),
			"username": user.Username,
			"email":    user.Email,
			"exp":      expirationTime.Unix(),
			"iat":      time.Now().Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(secret))
		assert.NoError(t, err)

		// Test
		validatedClaims, err := service.ValidateToken(tokenString)
		assert.NoError(t, err)
		assert.Equal(t, userID.String(), validatedClaims["sub"])
		assert.Equal(t, "testuser", validatedClaims["username"])
	})

	t.Run("Expired Token", func(t *testing.T) {
		claims := jwt.MapClaims{
			"sub": "some-id",
			"exp": time.Now().Add(-1 * time.Hour).Unix(), // Expired 1 hour ago
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(secret))
		assert.NoError(t, err)

		// Test
		_, err = service.ValidateToken(tokenString)
		assert.Error(t, err)
		assert.Equal(t, ErrExpiredToken, err)
	})

	t.Run("Wrong Secret", func(t *testing.T) {
		claims := jwt.MapClaims{
			"sub": "some-id",
			"exp": time.Now().Add(ttl).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		// Sign with WRONG secret
		tokenString, err := token.SignedString([]byte(wrongSecret))
		assert.NoError(t, err)

		// Test
		_, err = service.ValidateToken(tokenString)
		assert.Error(t, err)
		assert.Equal(t, ErrInvalidToken, err)
	})

	t.Run("Invalid Token Format", func(t *testing.T) {
		_, err := service.ValidateToken("not-a-token")
		assert.Error(t, err)
		assert.Equal(t, ErrInvalidToken, err)
	})

	t.Run("Token Signed with None Method", func(t *testing.T) {
		claims := jwt.MapClaims{
			"sub": "some-id",
			"exp": time.Now().Add(ttl).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
		tokenString, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
		// Note: The jwt library might not even allow signing this way easily depending on config,
		// but ValidateToken explicitly checks for HMAC method.

		if err == nil {
			_, err = service.ValidateToken(tokenString)
			assert.Error(t, err)
			assert.Equal(t, ErrInvalidToken, err)
		}
	})
}
