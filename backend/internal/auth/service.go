package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"resume-matcher/internal/models"
	"resume-matcher/internal/services/mail"
	"resume-matcher/internal/services/verification"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrExpiredToken       = errors.New("token has expired")
	ErrEmailInUse         = errors.New("email already in use")
)

// Service defines the interface for authentication operations
type Service interface {
	Register(email, username, password string) (*models.User, error)
	LoginWithRefreshNoProvider(email, password string) (accessToken string, refreshToken string, err error)
	LoginWithRefreshProvider(email, password, provider string) (accessToken string, refreshToken string, err error)
	RefreshAccessToken(refreshTokenString string) (string, error)
	RevokeRefreshToken(tokenString string) error
	ValidateToken(tokenString string) (jwt.MapClaims, error)
	GetUserByEmailAndProvider(email, provider string) (*models.User, error)
	VerifyEmail(token string) error
	ResendVerification(email string) error
	ForgotPassword(email string) error
	ResetPassword(token, newPassword string) error
	GetJWTSecret() []byte
	SetRefreshCookie(w http.ResponseWriter, refreshToken string, expiresAt time.Time)
	SetAccessCookie(w http.ResponseWriter, accessToken string, expiresAt time.Time)
	GetAccessTokenTTL() time.Duration
	GetRefreshTokenTTL() time.Duration
}

// AuthService provides authentication functionality
type AuthService struct {
	userRepo               models.UserRepository
	refreshTokenRepo       models.RefreshTokenRepository
	passwordResetTokenRepo models.PasswordResetTokenRepository
	verificationService    verification.Service
	mailService            mail.Service
	jwtSecret              []byte
}

// MinJWTSecretLength is the minimum required length for JWT secret (32 bytes = 256 bits)
const MinJWTSecretLength = 32

// NewAuthService creates a new authentication service
func NewAuthService(
	userRepo models.UserRepository,
	refreshTokenRepo models.RefreshTokenRepository,
	passwordResetTokenRepo models.PasswordResetTokenRepository,
	verificationService verification.Service,
	mailService mail.Service,
) Service {
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < MinJWTSecretLength {
		log.Fatalf("FATAL: JWT_SECRET must be at least %d characters long (current: %d). "+
			"Generate a secure secret with: openssl rand -base64 32", MinJWTSecretLength, len(jwtSecret))
	}

	return &AuthService{
		userRepo:               userRepo,
		refreshTokenRepo:       refreshTokenRepo,
		passwordResetTokenRepo: passwordResetTokenRepo,
		verificationService:    verificationService,
		mailService:            mailService,
		jwtSecret:              []byte(jwtSecret),
	}
}

func (s *AuthService) GetAccessTokenTTL() time.Duration {
	accessTokenExpiryStr := os.Getenv("AUTH_ACCESS_TOKEN_EXPIRY")
	accessTokenExpiry := 15 * time.Minute
	if accessTokenExpiryStr != "" {
		if d, err := time.ParseDuration(accessTokenExpiryStr); err == nil {
			accessTokenExpiry = d
		} else {
			log.Printf("Invalid ACCESS_TOKEN_EXPIRY format: %v, defaulting to 15m", err)
		}
	}

	return accessTokenExpiry
}

func (s *AuthService) GetRefreshTokenTTL() time.Duration {
	refreshTokenExpiryStr := os.Getenv("AUTH_REFRESH_TOKEN_EXPIRY")
	refreshTokenExpiry := 24 * time.Hour
	if refreshTokenExpiryStr != "" {
		if d, err := time.ParseDuration(refreshTokenExpiryStr); err == nil {
			refreshTokenExpiry = d
		} else {
			log.Printf("Invalid REFRESH_TOKEN_EXPIRY format: %v, defaulting to 24h", err)
		}
	}

	return refreshTokenExpiry
}

// Register creates a new user with the provided credentials
func (s *AuthService) Register(email, username, password string) (*models.User, error) {
	// Check if user already exists
	_, err := s.userRepo.GetUserByEmail(email)
	if err == nil {
		return nil, ErrEmailInUse
	}
	// Only proceed if the error was "user not found"
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// Hash the password
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	// Create the user
	user, err := s.userRepo.CreateUser(email, username, hashedPassword)
	if err != nil {
		return nil, err
	}

	// Initiate verification
	if err := s.verificationService.InitiateVerification(user.ID, user.Email); err != nil {
		return nil, err
	}

	return user, nil
}

// LoginWithRefreshNoProvider authenticates a user and returns both access and refresh tokens
func (s *AuthService) LoginWithRefreshNoProvider(email, password string) (accessToken string, refreshToken string, err error) {
	// Get the user from the database
	user, err := s.userRepo.GetVerifiedUserByEmailNoProvider(email)
	if err != nil {
		// Perform dummy password check to prevent timing attacks
		// This makes response time consistent whether user exists or not
		DummyPasswordCheck(password)
		return "", "", ErrInvalidCredentials
	}

	return s.loginRefresh(user, password)
}

func (s *AuthService) LoginWithRefreshProvider(email, password, provider string) (accessToken string, refreshToken string, err error) {
	user, err := s.userRepo.GetUserByEmailAndProvider(email, provider)
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	return s.loginRefresh(user, password)
}

func (s *AuthService) loginRefresh(user *models.User, password string) (accessToken string, refreshToken string, err error) {
	// OAuth users have the placeholder - they authenticate via provider, not password
	// Traditional users must verify password
	if user.PasswordHash == OAuthPasswordPlaceholder {
		// OAuth user - ensure they have a valid provider set
		if user.Provider == "" {
			return "", "", ErrInvalidCredentials
		}
		// Password verification is skipped for OAuth users
	} else {
		// Traditional user - verify password
		if err := VerifyPassword(user.PasswordHash, password); err != nil {
			return "", "", ErrInvalidCredentials
		}
	}

	// Generate an access token
	accessToken, err = s.generateAccessToken(user)
	if err != nil {
		return "", "", err
	}

	// Create a refresh token
	token, err := s.refreshTokenRepo.CreateRefreshToken(user.ID, s.GetRefreshTokenTTL())
	if err != nil {
		return "", "", err
	}

	return accessToken, token.Token, nil
}

func (s *AuthService) SetRefreshCookie(w http.ResponseWriter, refreshToken string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   os.Getenv("APP_ENV") == "prod",
		SameSite: http.SameSiteStrictMode, // Strict for better CSRF protection
	})
}

func (s *AuthService) SetAccessCookie(w http.ResponseWriter, accessToken string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: false, // Frontend needs to read this for API calls
		Secure:   os.Getenv("APP_ENV") == "prod",
		SameSite: http.SameSiteStrictMode, // Strict for better CSRF protection
	})
}

// RefreshAccessToken creates a new access token using a refresh token
func (s *AuthService) RefreshAccessToken(refreshTokenString string) (string, error) {
	token, err := s.refreshTokenRepo.GetRefreshToken(refreshTokenString)
	if err != nil {
		return "", ErrInvalidToken
	}

	if token.Revoked {
		return "", ErrInvalidToken
	}

	// Check if the token has expired
	if time.Now().After(token.ExpiresAt) {
		return "", ErrExpiredToken
	}

	// Get the user
	user, err := s.userRepo.GetUserByID(token.UserID)
	if err != nil {
		return "", err
	}

	// Verify user is still in good standing
	if !user.IsVerified {
		return "", ErrInvalidToken
	}

	// Generate a new access token
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}

// RevokeRefreshToken marks a refresh token as revoked
func (s *AuthService) RevokeRefreshToken(tokenString string) error {
	return s.refreshTokenRepo.RevokeRefreshToken(tokenString)
}

// generateAccessToken creates a new JWT access token
func (s *AuthService) generateAccessToken(user *models.User) (string, error) {
	// Set the expiration time
	expirationTime := time.Now().Add(s.GetAccessTokenTTL())
	// Create the JWT claims
	claims := jwt.MapClaims{
		"sub":      user.ID.String(),      // subject (user ID)
		"username": user.Username,         // custom claim
		"email":    user.Email,            // custom claim
		"exp":      expirationTime.Unix(), // expiration time
		"iat":      time.Now().Unix(),     // issued at time
	}
	// Create the token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Sign the token with our secret key
	tokenString, err := token.SignedString(
		s.GetJWTSecret(),
	)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

// ValidateToken verifies a JWT token and returns the claims
func (s *AuthService) ValidateToken(tokenString string) (jwt.MapClaims, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return s.GetJWTSecret(), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}
	// Extract and validate claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, ErrInvalidToken
}

// GetUserByEmailAndProvider retrieves a user by email and provider
func (s *AuthService) GetUserByEmailAndProvider(email, provider string) (*models.User, error) {
	return s.userRepo.GetUserByEmailAndProvider(email, provider)
}

func (s *AuthService) VerifyEmail(tokenString string) error {
	return s.verificationService.VerifyEmail(tokenString)
}

// ResendVerification re-sends user email using the verification service
func (s *AuthService) ResendVerification(email string) error {
	return s.verificationService.ResendVerification(email)
}

// ForgotPassword initiates the password reset process
func (s *AuthService) ForgotPassword(email string) error {
	// Find user by email
	user, err := s.userRepo.GetVerifiedUserByEmailNoProvider(email)
	if err != nil {
		// Silent failure to prevent email enumeration?
		// Or return specific error?
		// For improved UX in this MVP, we will return error, but in prod consider silent.
		// Actually, standard is usually "If an account exists..." message, but that's UI.
		// API can return 200 OK regardless, or error.
		// Let's return error for now so frontend knows.
		return err
	}

	// Invalidate existing tokens
	_ = s.passwordResetTokenRepo.DeleteAllTokensForUser(user.ID)

	// Generate reset token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	token := hex.EncodeToString(tokenBytes)

	// Save token (1 hour expiry)
	_, err = s.passwordResetTokenRepo.CreateToken(user.ID, token, 1*time.Hour)
	if err != nil {
		return err
	}

	// Send reset email
	// Assuming mailService has valid SendPasswordResetEmail method.
	// If not, we need to add it to mail.Service interface.
	// I'll assume I need to add that later or it exists.
	// Checking mail service usage in other file...
	// Wait, I haven't added SendPasswordResetEmail to mail service yet.
	// I should do that. For now, I will comment it out or add placeholder.
	// Actually, I can add it to the interface now.

	if err := s.mailService.SendPasswordResetEmail(user.Email, token); err != nil {
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	return nil
}

// ResetPassword validates the token and updates the user's password
func (s *AuthService) ResetPassword(token, newPassword string) error {
	// 1. Get the token
	resetToken, err := s.passwordResetTokenRepo.GetToken(token)
	if err != nil {
		// Token not found
		return ErrInvalidToken
	}

	// 2. Check expiration
	if time.Now().After(resetToken.ExpiresAt) {
		// Delete expired token to clean up? Or leave it to cron?
		// Better to delete it so they can't try again with expired token logic if we had one.
		_ = s.passwordResetTokenRepo.DeleteToken(token)
		return ErrExpiredToken
	}

	// 3. Hash new password
	hashedPassword, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	// 4. Update user password
	if err := s.userRepo.UpdateUserPassword(resetToken.UserID, hashedPassword); err != nil {
		return err
	}

	// 5. Invalidate token (delete it)
	if err := s.passwordResetTokenRepo.DeleteToken(token); err != nil {
		// Log error but success for user
		fmt.Printf("failed to delete used reset token: %v\n", err)
	}

	return nil
}

// GetJWTSecret returns the JWT secret key
func (s *AuthService) GetJWTSecret() []byte {
	return s.jwtSecret
}
