package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"resume-matcher/internal/middleware"
	"resume-matcher/internal/models"
	"resume-matcher/internal/payment"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockPaymentService mocks the payment service
type MockPaymentService struct {
	mock.Mock
}

func (m *MockPaymentService) CreatePayment(ctx context.Context, amount float64, orderID string) (*payment.PaymentResponse, error) {
	args := m.Called(ctx, amount, orderID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*payment.PaymentResponse), args.Error(1)
}

// MockPaymentRepository mocks the payment repository
type MockPaymentRepository struct {
	mock.Mock
}

func (m *MockPaymentRepository) CreatePayment(userID uuid.UUID, orderID string, amount float64, currency string, externalID string) (*models.Payment, error) {
	args := m.Called(userID, orderID, amount, currency, externalID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Payment), args.Error(1)
}

func (m *MockPaymentRepository) GetPaymentByOrderID(orderID string) (*models.Payment, error) {
	args := m.Called(orderID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Payment), args.Error(1)
}

func (m *MockPaymentRepository) UpdatePaymentStatus(orderID string, status string) error {
	args := m.Called(orderID, status)
	return args.Error(0)
}

func (m *MockPaymentRepository) UpdatePaymentStatusAtomic(orderID string, newStatus string, allowedCurrentStatuses []string) (bool, error) {
	args := m.Called(orderID, newStatus, allowedCurrentStatuses)
	return args.Bool(0), args.Error(1)
}

func (m *MockPaymentRepository) UpdatePaymentCreditsAwarded(orderID string, credits int) error {
	args := m.Called(orderID, credits)
	return args.Error(0)
}

func (m *MockPaymentRepository) IsWebhookProcessed(signatureHash string) (bool, error) {
	args := m.Called(signatureHash)
	return args.Bool(0), args.Error(1)
}

func (m *MockPaymentRepository) MarkWebhookProcessed(signatureHash, orderID string) error {
	args := m.Called(signatureHash, orderID)
	return args.Error(0)
}

func (m *MockPaymentRepository) CreateCreditTransaction(userID uuid.UUID, amount int, txType, referenceID, description string, balanceAfter int) error {
	args := m.Called(userID, amount, txType, referenceID, description, balanceAfter)
	return args.Error(0)
}

// MockUserRepository mocks the user repository for payment tests
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) CreateUser(email, username, passwordHash string) (*models.User, error) {
	args := m.Called(email, username, passwordHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByEmail(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetVerifiedUserByEmailNoProvider(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByEmailAndProvider(email, provider string) (*models.User, error) {
	args := m.Called(email, provider)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetUnverifiedUserByEmailNoProvider(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByID(id uuid.UUID) (*models.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) UpdateUserPassword(id uuid.UUID, passwordHash string) error {
	args := m.Called(id, passwordHash)
	return args.Error(0)
}

func (m *MockUserRepository) UpdateUserVerified(id uuid.UUID, verified bool) error {
	args := m.Called(id, verified)
	return args.Error(0)
}

func (m *MockUserRepository) CheckAndIncrementAnalysisCount(id uuid.UUID) (bool, error) {
	args := m.Called(id)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) AddCredits(id uuid.UUID, amount uint) (uint, error) {
	args := m.Called(id, amount)
	return args.Get(0).(uint), args.Error(1)
}

func (m *MockUserRepository) DeductCredit(id uuid.UUID) (bool, uint, error) {
	args := m.Called(id)
	return args.Bool(0), args.Get(1).(uint), args.Error(2)
}

func (m *MockUserRepository) RefundCredit(id uuid.UUID) (uint, error) {
	args := m.Called(id)
	return args.Get(0).(uint), args.Error(1)
}

func (m *MockUserRepository) GetCredits(id uuid.UUID) (uint, error) {
	args := m.Called(id)
	return args.Get(0).(uint), args.Error(1)
}

// Tests for calculateCredits function
func TestCalculateCredits(t *testing.T) {
	tests := []struct {
		name     string
		amount   float64
		expected uint
	}{
		{"$10 tier - exactly $10", 10.0, 26},
		{"$10 tier - $15", 15.0, 26},
		{"$10 tier - $19.99", 19.99, 26},
		{"$20 tier - exactly $20", 20.0, 56},
		{"$20 tier - $25", 25.0, 56},
		{"$20 tier - $100", 100.0, 56},
		{"Below minimum - $9.99", 9.99, 0},
		{"Below minimum - $5.00", 5.0, 0},
		{"Below minimum - $0", 0.0, 0},
		{"Negative amount", -5.0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateCredits(tt.amount)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Tests for tier boundaries
func TestCalculateCredits_TierBoundaries(t *testing.T) {
	assert.Equal(t, uint(0), calculateCredits(9.99), "Just below $10 should get 0 credits")
	assert.Equal(t, uint(26), calculateCredits(10.00), "$10 exactly should get 26 credits")
	assert.Equal(t, uint(26), calculateCredits(19.99), "Just below $20 should get 26 credits")
	assert.Equal(t, uint(56), calculateCredits(20.00), "$20 exactly should get 56 credits")
}

// Tests for CreatePaymentHandler validation
func TestCreatePaymentHandler_InvalidAmount(t *testing.T) {
	tests := []struct {
		name           string
		amount         float64
		currency       string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Amount below minimum",
			amount:         5.0,
			currency:       "usdttrc20",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Amount must be between",
		},
		{
			name:           "Amount above maximum",
			amount:         15000.0,
			currency:       "usdttrc20",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Amount must be between",
		},
		{
			name:           "Invalid currency - USD not allowed",
			amount:         10.0,
			currency:       "USD",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Only USDT TRC-20 is supported",
		},
		{
			name:           "Invalid currency - random",
			amount:         10.0,
			currency:       "XYZ",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Only USDT TRC-20 is supported",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockPaymentRepo := new(MockPaymentRepository)
			mockUserRepo := new(MockUserRepository)

			handler := &PaymentHandler{
				paymentRepo: mockPaymentRepo,
				userRepo:    mockUserRepo,
			}

			body := PaymentCreateRequest{
				Amount:   tt.amount,
				Currency: tt.currency,
			}
			jsonBody, _ := json.Marshal(body)

			req := httptest.NewRequest(http.MethodPost, "/api/payment/create", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			userID := uuid.New()
			ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
			req = req.WithContext(ctx)

			rr := httptest.NewRecorder()
			handler.CreatePaymentHandler(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

// Test payment amount constants
func TestPaymentConstants(t *testing.T) {
	assert.Equal(t, 10.0, MinPaymentAmount, "Minimum payment should be $10")
	assert.Equal(t, 10000.0, MaxPaymentAmount, "Maximum payment should be $10,000")
}

// Test tier info matches backend calculation
func TestTierConsistency(t *testing.T) {
	tiers := []struct {
		price          float64
		expectedTokens uint
		description    string
	}{
		{10.0, 26, "Standard tier with +6 bonus"},
		{20.0, 56, "Premium tier with +16 bonus"},
	}

	for _, tier := range tiers {
		t.Run(tier.description, func(t *testing.T) {
			credits := calculateCredits(tier.price)
			assert.Equal(t, tier.expectedTokens, credits,
				"Tier $%.0f should give %d tokens", tier.price, tier.expectedTokens)
		})
	}
}

// Test bonus token calculations
func TestBonusTokenCalculations(t *testing.T) {
	baseRate := 2.0 // 2 tokens per dollar

	t.Run("$10 tier has +6 bonus", func(t *testing.T) {
		expectedBase := uint(10 * baseRate) // 20 base tokens
		expectedBonus := uint(6)            // +6 bonus
		expectedTotal := expectedBase + expectedBonus
		actual := calculateCredits(10.0)
		assert.Equal(t, expectedTotal, actual, "$10 tier should have +6 bonus (26 total)")
	})

	t.Run("$20 tier has +16 bonus", func(t *testing.T) {
		expectedBase := uint(20 * baseRate) // 40 base tokens
		expectedBonus := uint(16)           // +16 bonus
		expectedTotal := expectedBase + expectedBonus
		actual := calculateCredits(20.0)
		assert.Equal(t, expectedTotal, actual, "$20 tier should have +16 bonus (56 total)")
	})
}

// Test only USDT TRC-20 currency is accepted
func TestOnlyUSDTTRC20Accepted(t *testing.T) {
	mockPaymentRepo := new(MockPaymentRepository)
	mockUserRepo := new(MockUserRepository)

	handler := &PaymentHandler{
		paymentRepo: mockPaymentRepo,
		userRepo:    mockUserRepo,
	}

	invalidCurrencies := []string{"USD", "EUR", "GBP", "BTC", "ETH", "usdt", "USDT"}

	for _, currency := range invalidCurrencies {
		t.Run("Reject "+currency, func(t *testing.T) {
			body := PaymentCreateRequest{
				Amount:   10.0,
				Currency: currency,
			}
			jsonBody, _ := json.Marshal(body)

			req := httptest.NewRequest(http.MethodPost, "/api/payment/create", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			userID := uuid.New()
			ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
			req = req.WithContext(ctx)

			rr := httptest.NewRecorder()
			handler.CreatePaymentHandler(rr, req)

			assert.Equal(t, http.StatusBadRequest, rr.Code, "Currency %s should be rejected", currency)
		})
	}
}
