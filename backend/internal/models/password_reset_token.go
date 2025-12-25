package models

import (
	"resume-matcher/internal/database"
	"time"

	"github.com/google/uuid"
)

// PasswordResetToken represents a token used for password reset
type PasswordResetToken struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	Token     string    `gorm:"unique;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time
}

// PasswordResetTokenRepository defines the interface for password reset token operations
type PasswordResetTokenRepository interface {
	CreateToken(userID uuid.UUID, token string, ttl time.Duration) (*PasswordResetToken, error)
	GetToken(token string) (*PasswordResetToken, error)
	DeleteToken(token string) error
	DeleteAllTokensForUser(userID uuid.UUID) error
}

// DBPasswordResetTokenRepository handles database operations for password reset tokens
type DBPasswordResetTokenRepository struct{}

// NewPasswordResetTokenRepository creates a new password reset token repository
func NewPasswordResetTokenRepository() PasswordResetTokenRepository {
	return &DBPasswordResetTokenRepository{}
}

// CreateToken creates a new password reset token in the database
func (r *DBPasswordResetTokenRepository) CreateToken(userID uuid.UUID, token string, ttl time.Duration) (*PasswordResetToken, error) {
	vt := &PasswordResetToken{
		ID:        uuid.New(),
		UserID:    userID,
		Token:     token,
		ExpiresAt: time.Now().Add(ttl),
		CreatedAt: time.Now(),
	}

	if err := database.DB.Create(vt).Error; err != nil {
		return nil, err
	}

	return vt, nil
}

// GetToken retrieves a password reset token by its string value
func (r *DBPasswordResetTokenRepository) GetToken(token string) (*PasswordResetToken, error) {
	var vt PasswordResetToken
	if err := database.DB.First(&vt, "token = ?", token).Error; err != nil {
		return nil, err
	}
	return &vt, nil
}

// DeleteToken removes a password reset token from the database
func (r *DBPasswordResetTokenRepository) DeleteToken(token string) error {
	return database.DB.Where("token = ?", token).Delete(&PasswordResetToken{}).Error
}

// DeleteAllTokensForUser removes all password reset tokens for a specific user
// Good for invalidating old tokens when generating a new one
func (r *DBPasswordResetTokenRepository) DeleteAllTokensForUser(userID uuid.UUID) error {
	return database.DB.Where("user_id = ?", userID).Delete(&PasswordResetToken{}).Error
}
