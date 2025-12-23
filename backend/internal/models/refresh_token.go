package models

import (
	"errors"
	"resume-matcher/internal/database"
	"time"

	"github.com/google/uuid"
)

// RefreshToken represents a refresh token in the system
type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	Token     string    `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	Revoked   bool      `gorm:"not null"`
}

// RefreshTokenRepository handles database operations for refresh tokens
type RefreshTokenRepository struct {
}

// NewRefreshTokenRepository creates a new refresh token repository
func NewRefreshTokenRepository() *RefreshTokenRepository {
	return &RefreshTokenRepository{}
}

// CreateRefreshToken creates a new refresh token for a user
func (r *RefreshTokenRepository) CreateRefreshToken(userID uuid.UUID, ttl time.Duration) (*RefreshToken, error) {
	// Generate a unique token identifier
	tokenID := uuid.New()
	token := &RefreshToken{
		ID:        tokenID,
		UserID:    userID,
		Token:     tokenID.String(),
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
func (r *RefreshTokenRepository) GetRefreshToken(tokenString string) (*RefreshToken, error) {
	var refreshToken RefreshToken
	if err := database.DB.First(&refreshToken, "token = ?", tokenString); err != nil {
		return nil, errors.New("Token not found")
	}

	return &refreshToken, nil
}

// RevokeRefreshToken marks a refresh token as revoked
func (r *RefreshTokenRepository) RevokeRefreshToken(tokenString string) error {
	err := database.DB.Model(&RefreshToken{}).Where("token = ?", tokenString).Update("revoked", true).Error
	if err != nil {
		return err
	}

	return nil
}
