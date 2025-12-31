package models

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"resume-matcher/internal/database"
	"time"

	"github.com/google/uuid"
)

// generateSecureToken creates a cryptographically secure random token
func generateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// RefreshToken represents a refresh token in the system
type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	Token     string    `gorm:"not null;index:idx_refresh_token"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	Revoked   bool      `gorm:"not null"`
}

// RefreshTokenRepository defines the interface for refresh token operations
type RefreshTokenRepository interface {
	CreateRefreshToken(userID uuid.UUID, ttl time.Duration) (*RefreshToken, error)
	GetRefreshToken(tokenString string) (*RefreshToken, error)
	RevokeRefreshToken(tokenString string) error
	RevokeAllUserTokens(userID uuid.UUID) error
}

// DBRefreshTokenRepository handles database operations for refresh tokens
type DBRefreshTokenRepository struct {
}

// NewRefreshTokenRepository creates a new refresh token repository
func NewRefreshTokenRepository() RefreshTokenRepository {
	return &DBRefreshTokenRepository{}
}

// CreateRefreshToken creates a new refresh token for a user
// Revokes all existing tokens for the user first (single session policy)
func (r *DBRefreshTokenRepository) CreateRefreshToken(userID uuid.UUID, ttl time.Duration) (*RefreshToken, error) {
	// Revoke all existing tokens for this user (enforce single session)
	if err := r.RevokeAllUserTokens(userID); err != nil {
		return nil, err
	}

	// Generate a cryptographically secure token (32 bytes = 256 bits)
	secureToken, err := generateSecureToken(32)
	if err != nil {
		return nil, err
	}

	token := &RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		Token:     secureToken,
		ExpiresAt: time.Now().Add(ttl),
		CreatedAt: time.Now(),
		Revoked:   false,
	}

	if err := database.DB.Create(token).Error; err != nil {
		return nil, err
	}

	return token, nil
}

// GetRefreshToken retrieves a refresh token by its token string
func (r *DBRefreshTokenRepository) GetRefreshToken(tokenString string) (*RefreshToken, error) {
	var refreshToken RefreshToken
	if err := database.DB.First(&refreshToken, "token = ?", tokenString).Error; err != nil {
		return nil, errors.New("token not found")
	}

	return &refreshToken, nil
}

// RevokeRefreshToken marks a refresh token as revoked
func (r *DBRefreshTokenRepository) RevokeRefreshToken(tokenString string) error {
	err := database.DB.Model(&RefreshToken{}).Where("token = ?", tokenString).Update("revoked", true).Error
	if err != nil {
		return err
	}

	return nil
}

// RevokeAllUserTokens revokes all refresh tokens for a user
func (r *DBRefreshTokenRepository) RevokeAllUserTokens(userID uuid.UUID) error {
	return database.DB.Model(&RefreshToken{}).Where("user_id = ? AND revoked = false", userID).Update("revoked", true).Error
}
