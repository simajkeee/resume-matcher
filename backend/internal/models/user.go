package models

import (
	"resume-matcher/internal/database"
	"time"

	"github.com/google/uuid"
)

// User represents a user in our system
type User struct {
	ID               uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email            string    `gorm:"unique;not null"`
	Provider         string    `gorm:"default:null"`
	ProviderID       string    `gorm:"default:null"`
	AvatarURL        string    `gorm:"default:null"`
	Username         string    `gorm:"default:null"`
	PasswordHash     string    `gorm:"default:null"`
	IsVerified       bool      `gorm:"default:false"`
	CreatedAt        time.Time
	LastLogin        *time.Time
	AnalysisCount    int        `gorm:"default:0"`
	LastAnalysisDate *time.Time `gorm:"default:null"`
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	CreateUser(email, username, passwordHash string) (*User, error)
	GetUserByEmail(email string) (*User, error)
	GetVerifiedUserByEmailNoProvider(email string) (*User, error)
	GetUserByEmailAndProvider(email, provider string) (*User, error)
	GetUnverifiedUserByEmailNoProvider(email string) (*User, error)
	GetUserByID(id uuid.UUID) (*User, error)
	UpdateUserPassword(id uuid.UUID, passwordHash string) error
	UpdateUserVerified(id uuid.UUID, verified bool) error
	CheckAndIncrementAnalysisCount(id uuid.UUID) (bool, error)
}

// DBUserRepository handles database operations for users
type DBUserRepository struct {
}

// NewUserRepository creates a new user repository
func NewUserRepository() UserRepository {
	return &DBUserRepository{}
}

// CreateUser adds a new user to the database
func (r *DBUserRepository) CreateUser(email, username, passwordHash string) (*User, error) {
	user := &User{
		ID:           uuid.New(),
		Email:        email,
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}

	if err := database.DB.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByEmail retrieves a user by their email address
func (r *DBUserRepository) GetUserByEmail(email string) (*User, error) {
	var user User
	if err := database.DB.First(&user, "email = ?", email).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// GetVerifiedUserByEmailNoProvider retrieves a user by their email address no provider is set
func (r *DBUserRepository) GetVerifiedUserByEmailNoProvider(email string) (*User, error) {
	var user User
	if err := database.DB.First(&user, "email = ? AND is_verified = true AND (provider is null OR provider = '')", email).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *DBUserRepository) GetUnverifiedUserByEmailNoProvider(email string) (*User, error) {
	var user User
	if err := database.DB.First(&user, "email = ? AND is_verified = false AND (provider is null OR provider = '')", email).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *DBUserRepository) GetUserByEmailAndProvider(email, provider string) (*User, error) {
	var user User
	if err := database.DB.First(&user, "email = ? AND provider = ?", email, provider).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserByID retrieves a user by their ID
func (r *DBUserRepository) GetUserByID(id uuid.UUID) (*User, error) {
	var user User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UpdateUserPassword updates the password hash of a user
func (r *DBUserRepository) UpdateUserPassword(id uuid.UUID, passwordHash string) error {
	return database.DB.Model(&User{}).Where("id = ?", id).Update("password_hash", passwordHash).Error
}

// UpdateUserVerified updates the verification status of a user
func (r *DBUserRepository) UpdateUserVerified(id uuid.UUID, verified bool) error {
	return database.DB.Model(&User{}).Where("id = ?", id).Update("is_verified", verified).Error
}

// CheckAndIncrementAnalysisCount checks if the user has reached the daily limit and increments the count if not.
// Returns true if allowed, false if limit reached.
func (r *DBUserRepository) CheckAndIncrementAnalysisCount(id uuid.UUID) (bool, error) {
	var user User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		return false, err
	}

	now := time.Now()
	// Reset count if last analysis was on a different day
	if user.LastAnalysisDate == nil || user.LastAnalysisDate.Day() != now.Day() || user.LastAnalysisDate.Month() != now.Month() || user.LastAnalysisDate.Year() != now.Year() {
		user.AnalysisCount = 0
	}

	if user.AnalysisCount >= 5 {
		return false, nil
	}

	user.AnalysisCount++
	user.LastAnalysisDate = &now

	if err := database.DB.Save(&user).Error; err != nil {
		return false, err
	}

	return true, nil
}
