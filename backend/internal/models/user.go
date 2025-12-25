package models

import (
	"resume-matcher/internal/database"
	"time"

	"github.com/google/uuid"
)

// User represents a user in our system
type User struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email        string    `gorm:"unique;not null"`
	Provider     string    `gorm:"default:null"`
	ProviderID   string    `gorm:"default:null"`
	AvatarURL    string    `gorm:"default:null"`
	Username     string    `gorm:"default:null"`
	PasswordHash string    `gorm:"default:null"`
	IsVerified   bool      `gorm:"default:false"`
	CreatedAt    time.Time
	LastLogin    *time.Time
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
	if err := database.DB.First(&user, "email = ? AND is_verified = true AND provider is null", email).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *DBUserRepository) GetUnverifiedUserByEmailNoProvider(email string) (*User, error) {
	var user User
	if err := database.DB.First(&user, "email = ? AND is_verified = false AND provider is null", email).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// TODO how is google flow working? should is_verified field be checked?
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
