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
	CreatedAt         time.Time `gorm:"not null"`
	UpdatedAt         time.Time `gorm:"not null"`
}

// PaymentRepository defines the interface for payment data operations
type PaymentRepository interface {
	CreatePayment(userID uuid.UUID, orderID string, amount float64, currency string, externalID string) (*Payment, error)
	GetPaymentByOrderID(orderID string) (*Payment, error)
	UpdatePaymentStatus(orderID string, status string) error
	UpdatePaymentStatusAtomic(orderID string, newStatus string, allowedCurrentStatuses []string) (bool, error)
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
