package models

import (
	"encoding/json"
	"resume-matcher/internal/database"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type LastAnalysis struct {
	FormResume         string   `json:"form_resume"`
	FormJobDescription string   `json:"form_job_description"`
	Score              int      `json:"score"`
	MissingKeywords    []string `json:"missing_keywords"`
	AISuggestion       string   `json:"ai_suggestions"`
	OptimizedResume    string   `json:"optimized_resume"`
	ReadyToOptimize    bool     `json:"ready_to_optimize"`
}

// User represents a user in our system
type User struct {
	ID                  uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Email               string         `gorm:"unique;not null" json:"email"`
	Provider            string         `gorm:"default:null" json:"provider"`
	ProviderID          string         `gorm:"default:null" json:"provider_id"`
	AvatarURL           string         `gorm:"default:null" json:"avatar_url"`
	Username            string         `gorm:"default:null" json:"username"`
	PasswordHash        string         `gorm:"default:null" json:"-"`
	IsVerified          bool           `gorm:"default:false" json:"is_verified"`
	CreatedAt           time.Time      `json:"created_at"`
	LastLogin           *time.Time     `json:"last_login"`
	AnalysisCount       int            `gorm:"default:0" json:"analysis_count"`
	LastAnalysisDate    *time.Time     `gorm:"default:null" json:"last_analysis_date"`
	Credits             uint           `gorm:"default:0" json:"credits"`
	DailyCredits        uint           `gorm:"default:5" json:"daily_credits"`
	DailyCreditsResetAt time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"daily_credits_reset_at"`
	LastActionAt        *time.Time     `gorm:"default:null" json:"last_action_at"`
	DailyActionCount    uint           `gorm:"default:0" json:"daily_action_count"`
	DailyActionResetAt  time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"daily_action_reset_at"`
	LastAnalysisResult  datatypes.JSON `gorm:"type:jsonb;default:null" json:"last_analysis_result"`
}

func (u *User) GetLastAnalysisResult() (*LastAnalysis, error) {
	if len(u.LastAnalysisResult) == 0 {
		return nil, nil
	}

	var la LastAnalysis
	if err := json.Unmarshal(u.LastAnalysisResult, &la); err != nil {
		return nil, err
	}

	return &la, nil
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

	ConsumeFreeCredit(id uuid.UUID) (success bool, remainingCredits uint, err error)
	ConsumeTokens(id uuid.UUID, amount uint) (success bool, remainingTokens uint, err error)
	ResetDailyCreditsIfNeeded(id uuid.UUID) error
	CheckVelocityLimit(id uuid.UUID) error
	CheckDailyCap(id uuid.UUID) error
	IncrementActionCount(id uuid.UUID) error
	RefundTokens(id uuid.UUID, amount uint) (uint, error)

	GetUsersLastAnalysis(id uuid.UUID) (*LastAnalysis, error)
	UpdateLastAnalysis(id uuid.UUID, analysis *LastAnalysis) error
}

// DBUserRepository handles database operations for users
type DBUserRepository struct {
}

// NewUserRepository creates a new user repository
func NewUserRepository() UserRepository {
	return &DBUserRepository{}
}

func (r *DBUserRepository) GetUsersLastAnalysis(id uuid.UUID) (*LastAnalysis, error) {
	var lastAnalysis LastAnalysis
	if err := database.DB.Model(&User{}).Select("last_analysis_result").First(&lastAnalysis, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &lastAnalysis, nil
}

func (r *DBUserRepository) UpdateLastAnalysis(id uuid.UUID, analysis *LastAnalysis) error {
	jsonData, err := json.Marshal(analysis)
	if err != nil {
		return err
	}

	return database.DB.Model(&User{}).
		Where("id = ?", id).
		Update("last_analysis_result", datatypes.JSON(jsonData)).Error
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

const (
	DailyCreditsAmount = 5
	MaxDailyActions    = 100
	VelocityLimitSecs  = 3
)

// ResetDailyCreditsIfNeeded checks if 24 hours have passed and resets daily credits to 5
func (r *DBUserRepository) ResetDailyCreditsIfNeeded(id uuid.UUID) error {
	now := time.Now()
	yesterday := now.Add(-24 * time.Hour)

	result := database.DB.Model(&User{}).
		Where("id = ? AND daily_credits_reset_at < ?", id, yesterday).
		Updates(map[string]interface{}{
			"daily_credits":          DailyCreditsAmount,
			"daily_credits_reset_at": now,
		})

	return result.Error
}

// ConsumeFreeCredit atomically deducts 1 daily credit if available
// Returns (success, remainingCredits, error)
func (r *DBUserRepository) ConsumeFreeCredit(id uuid.UUID) (bool, uint, error) {
	if err := r.ResetDailyCreditsIfNeeded(id); err != nil {
		return false, 0, err
	}

	result := database.DB.Model(&User{}).
		Where("id = ? AND daily_credits > 0", id).
		Update("daily_credits", database.DB.Raw("daily_credits - 1"))

	if result.Error != nil {
		return false, 0, result.Error
	}

	if result.RowsAffected == 0 {
		return false, 0, nil
	}

	var user User
	if err := database.DB.Select("daily_credits").First(&user, "id = ?", id).Error; err != nil {
		return true, 0, err
	}

	return true, user.DailyCredits, nil
}

// ConsumeTokens atomically deducts tokens from purchased balance
// Returns (success, remainingTokens, error)
func (r *DBUserRepository) ConsumeTokens(id uuid.UUID, amount uint) (bool, uint, error) {
	result := database.DB.Model(&User{}).
		Where("id = ? AND credits >= ?", id, amount).
		Update("credits", database.DB.Raw("credits - ?", amount))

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

// CheckVelocityLimit returns error if less than 10 seconds since last action
func (r *DBUserRepository) CheckVelocityLimit(id uuid.UUID) error {
	var user User
	if err := database.DB.Select("last_action_at").First(&user, "id = ?", id).Error; err != nil {
		return err
	}

	if user.LastActionAt != nil {
		timeSinceLastAction := time.Since(*user.LastActionAt)
		if timeSinceLastAction < VelocityLimitSecs*time.Second {
			return &VelocityLimitError{
				WaitSeconds: VelocityLimitSecs - int(timeSinceLastAction.Seconds()),
			}
		}
	}

	return nil
}

// CheckDailyCap returns error if user has reached 100 actions today
func (r *DBUserRepository) CheckDailyCap(id uuid.UUID) error {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	result := database.DB.Model(&User{}).
		Where("id = ? AND (daily_action_reset_at IS NULL OR daily_action_reset_at < ?)", id, today).
		Updates(map[string]interface{}{
			"daily_action_count":    0,
			"daily_action_reset_at": now,
		})

	if result.Error != nil {
		return result.Error
	}

	var user User
	if err := database.DB.Select("daily_action_count").First(&user, "id = ?", id).Error; err != nil {
		return err
	}

	if user.DailyActionCount >= MaxDailyActions {
		return &DailyCapError{}
	}

	return nil
}

// IncrementActionCount increments daily action count and updates LastActionAt
func (r *DBUserRepository) IncrementActionCount(id uuid.UUID) error {
	now := time.Now()
	return database.DB.Model(&User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"daily_action_count": database.DB.Raw("daily_action_count + 1"),
			"last_action_at":     now,
		}).Error
}

// RefundTokens atomically adds tokens back (for failed operations)
func (r *DBUserRepository) RefundTokens(id uuid.UUID, amount uint) (uint, error) {
	err := database.DB.Model(&User{}).
		Where("id = ? AND credits + ? <= ?", id, amount, MaxCredits).
		Update("credits", database.DB.Raw("credits + ?", amount)).Error
	if err != nil {
		return 0, err
	}

	var user User
	if err := database.DB.Select("credits").First(&user, "id = ?", id).Error; err != nil {
		return 0, err
	}

	return user.Credits, nil
}

// VelocityLimitError is returned when user exceeds velocity limit
type VelocityLimitError struct {
	WaitSeconds int
}

func (e *VelocityLimitError) Error() string {
	return "velocity limit exceeded, please wait before next action"
}

// DailyCapError is returned when user exceeds daily action cap
type DailyCapError struct{}

func (e *DailyCapError) Error() string {
	return "daily action limit reached (100 actions per day)"
}
