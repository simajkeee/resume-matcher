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
	CreatedAt    time.Time
	LastLogin    *time.Time
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	CreateUser(email, username, passwordHash string) (*User, error)
	GetUserByEmail(email string) (*User, error)
	GetUserByEmailNoProvider(email string) (*User, error)
	GetUserByEmailAndProvider(email, provider string) (*User, error)
	GetUserByID(id uuid.UUID) (*User, error)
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

// GetUserByEmailNoProvider retrieves a user by their email address no provider is set
func (r *DBUserRepository) GetUserByEmailNoProvider(email string) (*User, error) {
	var user User
	if err := database.DB.First(&user, "email = ? AND provider is null", email).Error; err != nil {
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
