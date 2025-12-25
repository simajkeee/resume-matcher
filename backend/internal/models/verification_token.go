package models

import (
	"resume-matcher/internal/database"
	"time"

	"github.com/google/uuid"
)

// VerificationToken represents a token used for email verification
type VerificationToken struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	Token     string    `gorm:"unique;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time
}

// VerificationTokenRepository defines the interface for verification token operations
type VerificationTokenRepository interface {
	CreateToken(userID uuid.UUID, token string, ttl time.Duration) (*VerificationToken, error)
	GetToken(token string) (*VerificationToken, error)
	DeleteToken(token string) error
}

// DBVerificationTokenRepository handles database operations for verification tokens
type DBVerificationTokenRepository struct{}

// NewVerificationTokenRepository creates a new verification token repository
func NewVerificationTokenRepository() VerificationTokenRepository {
	return &DBVerificationTokenRepository{}
}

// CreateToken creates a new verification token in the database
func (r *DBVerificationTokenRepository) CreateToken(userID uuid.UUID, token string, ttl time.Duration) (*VerificationToken, error) {
	vt := &VerificationToken{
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

// GetToken retrieves a verification token by its string value
func (r *DBVerificationTokenRepository) GetToken(token string) (*VerificationToken, error) {
	var vt VerificationToken
	if err := database.DB.First(&vt, "token = ?", token).Error; err != nil {
		return nil, err
	}
	return &vt, nil
}

// DeleteToken removes a verification token from the database
func (r *DBVerificationTokenRepository) DeleteToken(token string) error {
	return database.DB.Where("token = ?", token).Delete(&VerificationToken{}).Error
}
