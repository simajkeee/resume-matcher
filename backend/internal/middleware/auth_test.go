package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"resume-matcher/internal/models"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthService is a mock implementation of auth.Service
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(email, username, password string) (*models.User, error) {
	args := m.Called(email, username, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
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

func (m *MockAuthService) GetUserByEmailAndProvider(email, provider string) (*models.User, error) {
	args := m.Called(email, provider)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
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

func TestAuthMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		authHeader     string
		setupMock      func(*MockAuthService)
		expectedStatus int
		expectUserID   bool
	}{
		{
			name:           "Missing Authorization Header",
			authHeader:     "",
			setupMock:      func(m *MockAuthService) {},
			expectedStatus: http.StatusUnauthorized,
			expectUserID:   false,
		},
		{
			name:           "Invalid Authorization Header Format",
			authHeader:     "InvalidFormat",
			setupMock:      func(m *MockAuthService) {},
			expectedStatus: http.StatusUnauthorized,
			expectUserID:   false,
		},
		{
			name:           "Bearer Token Missing",
			authHeader:     "Bearer", // missing token part
			setupMock:      func(m *MockAuthService) {},
			expectedStatus: http.StatusUnauthorized,
			expectUserID:   false,
		},
		{
			name:       "Invalid Token",
			authHeader: "Bearer invalid-token",
			setupMock: func(m *MockAuthService) {
				m.On("ValidateToken", "invalid-token").Return(nil, errors.New("invalid token"))
			},
			expectedStatus: http.StatusUnauthorized,
			expectUserID:   false,
		},
		{
			name:       "Valid Token",
			authHeader: "Bearer valid-token",
			setupMock: func(m *MockAuthService) {
				userID := uuid.New().String()
				claims := jwt.MapClaims{
					"sub": userID,
				}
				m.On("ValidateToken", "valid-token").Return(claims, nil)
			},
			expectedStatus: http.StatusOK,
			expectUserID:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockAuthService := new(MockAuthService)
			tt.setupMock(mockAuthService)

			handler := AuthMiddleware(mockAuthService)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				if tt.expectUserID {
					_, ok := GetUserID(r)
					assert.True(t, ok, "UserID should be present in context")
				}
			}))

			req := httptest.NewRequest("GET", "/", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockAuthService.AssertExpectations(t)
		})
	}
}
