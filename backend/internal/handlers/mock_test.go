package handlers

import (
	"net/http"
	internalModels "resume-matcher/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/mock"
)

// MockAuthService is a mock implementation of auth.Service
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(email, username, password string) (*internalModels.User, error) {
	args := m.Called(email, username, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*internalModels.User), args.Error(1)
}

func (m *MockAuthService) LoginWithRefreshNoProvider(email, password string) (string, string, error) {
	args := m.Called(email, password)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockAuthService) LoginWithRefreshProvider(email, password, provider string) (string, string, error) {
	args := m.Called(email, password, provider)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockAuthService) RefreshAccessToken(refreshTokenString string) (string, error) {
	args := m.Called(refreshTokenString)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) RevokeRefreshToken(tokenString string) error {
	args := m.Called(tokenString)
	return args.Error(0)
}

func (m *MockAuthService) ValidateToken(tokenString string) (jwt.MapClaims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(jwt.MapClaims), args.Error(1)
}

func (m *MockAuthService) GetUserByEmailAndProvider(email, provider string) (*internalModels.User, error) {
	args := m.Called(email, provider)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*internalModels.User), args.Error(1)
}

func (m *MockAuthService) VerifyEmail(token string) error {
	args := m.Called(token)
	return args.Error(0)
}

func (m *MockAuthService) ResendVerification(email string) error {
	args := m.Called(email)
	return args.Error(0)
}

func (m *MockAuthService) ForgotPassword(email string) error {
	args := m.Called(email)
	return args.Error(0)
}

func (m *MockAuthService) ResetPassword(token, newPassword string) error {
	args := m.Called(token, newPassword)
	return args.Error(0)
}

func (m *MockAuthService) GetJWTSecret() []byte {
	args := m.Called()
	return args.Get(0).([]byte)
}

func (m *MockAuthService) SetRefreshCookie(w http.ResponseWriter, refreshToken string, expiresAt time.Time) {
	m.Called(w, refreshToken, expiresAt)
}

func (m *MockAuthService) SetAccessCookie(w http.ResponseWriter, accessToken string, expiresAt time.Time) {
	m.Called(w, accessToken, expiresAt)
}

func (m *MockAuthService) GetAccessTokenTTL() time.Duration {
	args := m.Called()
	return args.Get(0).(time.Duration)
}

func (m *MockAuthService) GetRefreshTokenTTL() time.Duration {
	args := m.Called()
	return args.Get(0).(time.Duration)
}
