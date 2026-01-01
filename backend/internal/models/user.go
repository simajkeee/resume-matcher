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
	Credits          uint       `gorm:"default:0"`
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
	AddCredits(id uuid.UUID, amount uint) (uint, error)
	DeductCredit(id uuid.UUID) (bool, uint, error)
	RefundCredit(id uuid.UUID) (uint, error)
	GetCredits(id uuid.UUID) (uint, error)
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
		Credits:      0, // Explicitly init with 0, though default handles it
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
// Uses atomic database operations to prevent race conditions from concurrent requests.
func (r *DBUserRepository) CheckAndIncrementAnalysisCount(id uuid.UUID) (bool, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// First, try to reset if it's a new day using atomic UPDATE with WHERE clause
	// This atomically resets count to 1 if it's a new day
	resetResult := database.DB.Model(&User{}).
		Where("id = ? AND (last_analysis_date IS NULL OR last_analysis_date < ?)", id, today).
		Updates(map[string]interface{}{
			"analysis_count":     1,
			"last_analysis_date": now,
		})

	if resetResult.Error != nil {
		return false, resetResult.Error
	}

	// If reset occurred (new day), allow the analysis
	if resetResult.RowsAffected > 0 {
		return true, nil
	}

	// Not a new day - try to atomically increment if under limit
	// This prevents race conditions by using WHERE clause with condition
	incrementResult := database.DB.Model(&User{}).
		Where("id = ? AND analysis_count < 5", id).
		Updates(map[string]interface{}{
			"analysis_count":     database.DB.Raw("analysis_count + 1"),
			"last_analysis_date": now,
		})

	if incrementResult.Error != nil {
		return false, incrementResult.Error
	}

	// If no rows affected, limit was reached
	return incrementResult.RowsAffected > 0, nil
}

// MaxCredits is the maximum credits a user can hold
const MaxCredits uint = 10000

// AddCredits atomically adds credits to a user's account
// Returns the new balance after adding credits
func (r *DBUserRepository) AddCredits(id uuid.UUID, amount uint) (uint, error) {
	var user User
	err := database.DB.Model(&User{}).
		Where("id = ? AND credits + ? <= ?", id, amount, MaxCredits).
		Update("credits", database.DB.Raw("credits + ?", amount)).Error
	if err != nil {
		return 0, err
	}
	if err := database.DB.Select("credits").First(&user, "id = ?", id).Error; err != nil {
		return 0, err
	}
	return user.Credits, nil
}

// DeductCredit atomically deducts 1 credit if balance > 0
// Returns (success, newBalance, error)
func (r *DBUserRepository) DeductCredit(id uuid.UUID) (bool, uint, error) {
	result := database.DB.Model(&User{}).
		Where("id = ? AND credits > 0", id).
		Update("credits", database.DB.Raw("credits - 1"))

	if result.Error != nil {
		return false, 0, result.Error
	}

	if result.RowsAffected == 0 {
		return false, 0, nil
	}

	var user User
	if err := database.DB.Select("credits").First(&user, "id = ?", id).Error; err != nil {
		return true, 0, err
	}
	return true, user.Credits, nil
}

// RefundCredit atomically adds 1 credit back (for failed operations)
// Returns the new balance
func (r *DBUserRepository) RefundCredit(id uuid.UUID) (uint, error) {
	err := database.DB.Model(&User{}).
		Where("id = ?", id).
		Update("credits", database.DB.Raw("credits + 1")).Error
	if err != nil {
		return 0, err
	}
	var user User
	if err := database.DB.Select("credits").First(&user, "id = ?", id).Error; err != nil {
		return 0, err
	}
	return user.Credits, nil
}

// GetCredits returns the current credit balance for a user
func (r *DBUserRepository) GetCredits(id uuid.UUID) (uint, error) {
	var user User
	if err := database.DB.Select("credits").First(&user, "id = ?", id).Error; err != nil {
		return 0, err
	}
	return user.Credits, nil
}
