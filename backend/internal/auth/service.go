package auth

import (
	"errors"
	"resume-matcher/internal/models"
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
	Login(email, password string) (string, error)
	LoginWithRefresh(email, password string, refreshTokenTTL time.Duration) (accessToken string, refreshToken string, err error)
	RefreshAccessToken(refreshTokenString string) (string, error)
	RevokeRefreshToken(tokenString string) error
	ValidateToken(tokenString string) (jwt.MapClaims, error)
	GetUserByEmailAndProvider(email, provider string) (*models.User, error)
	VerifyEmail(token string) error
	ResendVerification(email string) error
}

// AuthService provides authentication functionality
type AuthService struct {
	userRepo            models.UserRepository
	refreshTokenRepo    models.RefreshTokenRepository
	verificationService verification.Service
	jwtSecret           []byte
	accessTokenTTL      time.Duration
}

// NewAuthService creates a new authentication service
func NewAuthService(userRepo models.UserRepository, refreshTokenRepo models.RefreshTokenRepository, verificationService verification.Service, jwtSecret string, accessTokenTTL time.Duration) Service {
	return &AuthService{
		userRepo:            userRepo,
		refreshTokenRepo:    refreshTokenRepo,
		verificationService: verificationService,
		jwtSecret:           []byte(jwtSecret),
		accessTokenTTL:      accessTokenTTL,
	}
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

// Login authenticates a user and returns an access token
func (s *AuthService) Login(email, password string) (string, error) {
	// Get the user from the database
	user, err := s.userRepo.GetUserByEmailNoProvider(email)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	// Verify the password
	if err := VerifyPassword(user.PasswordHash, password); err != nil {
		return "", ErrInvalidCredentials
	}
	// Generate an access token
	token, err := s.generateAccessToken(user)
	if err != nil {
		return "", err
	}
	return token, nil
}

// LoginWithRefresh authenticates a user and returns both access and refresh tokens
func (s *AuthService) LoginWithRefresh(email, password string, refreshTokenTTL time.Duration) (accessToken string, refreshToken string, err error) {
	// Get the user from the database
	user, err := s.userRepo.GetUserByEmailNoProvider(email)
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	// Verify the password
	if err := VerifyPassword(user.PasswordHash, password); err != nil {
		return "", "", ErrInvalidCredentials
	}

	// Generate an access token
	accessToken, err = s.generateAccessToken(user)
	if err != nil {
		return "", "", err
	}

	// Create a refresh token
	token, err := s.refreshTokenRepo.CreateRefreshToken(user.ID, refreshTokenTTL)
	if err != nil {
		return "", "", err
	}

	return accessToken, token.Token, nil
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
	expirationTime := time.Now().Add(s.accessTokenTTL)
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
	tokenString, err := token.SignedString(s.jwtSecret)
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
		return s.jwtSecret, nil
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
