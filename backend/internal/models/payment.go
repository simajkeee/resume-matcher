package models

import (
	"resume-matcher/internal/database"
	"time"

	"github.com/google/uuid"
)

// Payment represents a payment record in the system
type Payment struct {
	ID                uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID            uuid.UUID `gorm:"type:uuid;not null"`
	OrderID           string    `gorm:"uniqueIndex;not null"`
	Amount            float64   `gorm:"not null"`
	Currency          string    `gorm:"not null"`
	Status            string    `gorm:"not null"` // e.g., "waiting", "confirming", "confirmed", "finished", "failed"
	ExternalPaymentID string    `gorm:"index"`    // ID from NOWPayments
	Service           string    `gorm:"default:'nowpayments'"`
	CreditsAwarded    int       `gorm:"default:0"`
	CreatedAt         time.Time `gorm:"not null"`
	UpdatedAt         time.Time `gorm:"not null"`
}

// ProcessedWebhook tracks processed webhook signatures to prevent replay attacks
type ProcessedWebhook struct {
	ID            uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SignatureHash string    `gorm:"uniqueIndex;not null;size:128"`
	OrderID       string    `gorm:"index;not null"`
	ProcessedAt   time.Time `gorm:"not null"`
}

// CreditTransaction records all credit operations for audit trail
type CreditTransaction struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;index;not null"`
	Amount      int       `gorm:"not null"` // positive for credit, negative for debit
	Type        string    `gorm:"not null"` // "purchase", "usage", "refund"
	ReferenceID string    `gorm:"index"`    // OrderID or operation ID
	Description string
	BalanceAfter int       `gorm:"not null"`
	CreatedAt    time.Time `gorm:"not null"`
}

// PaymentRepository defines the interface for payment data operations
type PaymentRepository interface {
	CreatePayment(userID uuid.UUID, orderID string, amount float64, currency string, externalID string) (*Payment, error)
	GetPaymentByOrderID(orderID string) (*Payment, error)
	UpdatePaymentStatus(orderID string, status string) error
	UpdatePaymentStatusAtomic(orderID string, newStatus string, allowedCurrentStatuses []string) (bool, error)
	UpdatePaymentCreditsAwarded(orderID string, credits int) error
	IsWebhookProcessed(signatureHash string) (bool, error)
	MarkWebhookProcessed(signatureHash, orderID string) error
	CreateCreditTransaction(userID uuid.UUID, amount int, txType, referenceID, description string, balanceAfter int) error
}

// DBPaymentRepository handles database operations for payments
type DBPaymentRepository struct {
}

// NewPaymentRepository creates a new payment repository
func NewPaymentRepository() PaymentRepository {
	return &DBPaymentRepository{}
}

// CreatePayment creates a new payment record
func (r *DBPaymentRepository) CreatePayment(userID uuid.UUID, orderID string, amount float64, currency string, externalID string) (*Payment, error) {
	payment := &Payment{
		ID:                uuid.New(),
		UserID:            userID,
		OrderID:           orderID,
		Amount:            amount,
		Currency:          currency,
		Status:            "created",
		ExternalPaymentID: externalID,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := database.DB.Create(payment).Error; err != nil {
		return nil, err
	}

	return payment, nil
}

// GetPaymentByOrderID retrieves a payment by its order ID
func (r *DBPaymentRepository) GetPaymentByOrderID(orderID string) (*Payment, error) {
	var payment Payment
	if err := database.DB.First(&payment, "order_id = ?", orderID).Error; err != nil {
		return nil, err
	}
	return &payment, nil
}

// UpdatePaymentStatus updates the status of a payment by OrderID
func (r *DBPaymentRepository) UpdatePaymentStatus(orderID string, status string) error {
	return database.DB.Model(&Payment{}).Where("order_id = ?", orderID).Updates(map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}).Error
}

// UpdatePaymentStatusAtomic atomically updates payment status only if current status is in allowed list
// Returns true if update was performed, false if status was already terminal
func (r *DBPaymentRepository) UpdatePaymentStatusAtomic(orderID string, newStatus string, allowedCurrentStatuses []string) (bool, error) {
	result := database.DB.Model(&Payment{}).
		Where("order_id = ? AND status IN ?", orderID, allowedCurrentStatuses).
		Updates(map[string]interface{}{
			"status":     newStatus,
			"updated_at": time.Now(),
		})

	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

// UpdatePaymentCreditsAwarded records the credits awarded for a payment
func (r *DBPaymentRepository) UpdatePaymentCreditsAwarded(orderID string, credits int) error {
	return database.DB.Model(&Payment{}).Where("order_id = ?", orderID).
		Update("credits_awarded", credits).Error
}

// IsWebhookProcessed checks if a webhook with this signature has already been processed
func (r *DBPaymentRepository) IsWebhookProcessed(signatureHash string) (bool, error) {
	var count int64
	err := database.DB.Model(&ProcessedWebhook{}).Where("signature_hash = ?", signatureHash).Count(&count).Error
	return count > 0, err
}

// MarkWebhookProcessed records a webhook signature as processed
func (r *DBPaymentRepository) MarkWebhookProcessed(signatureHash, orderID string) error {
	webhook := &ProcessedWebhook{
		ID:            uuid.New(),
		SignatureHash: signatureHash,
		OrderID:       orderID,
		ProcessedAt:   time.Now(),
	}
	return database.DB.Create(webhook).Error
}

// CreateCreditTransaction creates an audit log entry for credit operations
func (r *DBPaymentRepository) CreateCreditTransaction(userID uuid.UUID, amount int, txType, referenceID, description string, balanceAfter int) error {
	tx := &CreditTransaction{
		ID:           uuid.New(),
		UserID:       userID,
		Amount:       amount,
		Type:         txType,
		ReferenceID:  referenceID,
		Description:  description,
		BalanceAfter: balanceAfter,
		CreatedAt:    time.Now(),
	}
	return database.DB.Create(tx).Error
}
