package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"resume-matcher/internal/middleware"
	"resume-matcher/internal/models"
	"resume-matcher/internal/payment"
)

const (
	MinPaymentAmount = 1.0
	MaxPaymentAmount = 10000.0
)

var allowedCurrencies = map[string]bool{
	"USD": true,
	"EUR": true,
	"GBP": true,
}

// PaymentHandler handles payment-related requests
type PaymentHandler struct {
	paymentService *payment.Service
	paymentRepo    models.PaymentRepository
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(service *payment.Service, repo models.PaymentRepository) *PaymentHandler {
	return &PaymentHandler{
		paymentService: service,
		paymentRepo:    repo,
	}
}

// PaymentCreateRequest represents schema for creating a payment
type PaymentCreateRequest struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// generateSecureOrderID creates a cryptographically secure order ID
func generateSecureOrderID(userIDPrefix string) string {
	randomBytes := make([]byte, 8)
	rand.Read(randomBytes)
	return fmt.Sprintf("ord_%s_%s", userIDPrefix, hex.EncodeToString(randomBytes))
}

// CreatePaymentHandler generates a new payment
func (h *PaymentHandler) CreatePaymentHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		sendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req PaymentCreateRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	// Validate amount bounds
	if req.Amount < MinPaymentAmount || req.Amount > MaxPaymentAmount {
		sendErrorResponse(w, http.StatusBadRequest,
			fmt.Sprintf("Amount must be between $%.2f and $%.2f", MinPaymentAmount, MaxPaymentAmount))
		return
	}

	// Validate currency whitelist
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if !allowedCurrencies[currency] {
		sendErrorResponse(w, http.StatusBadRequest, "Unsupported currency")
		return
	}

	// Generate secure Order ID
	orderID := generateSecureOrderID(userID.String()[:8])

	// Call NOWPayments
	resp, err := h.paymentService.CreatePayment(r.Context(), req.Amount, currency, orderID)
	if err != nil {
		sendErrorResponse(w, http.StatusInternalServerError, "Payment service temporarily unavailable")
		return
	}

	// Save to DB
	_, err = h.paymentRepo.CreatePayment(userID, orderID, req.Amount, currency, resp.PaymentId)
	if err != nil {
		slog.ErrorContext(r.Context(), "payment_db_create_failed", slog.String("order_id", orderID))
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to record payment")
		return
	}

	sendSuccessResponse(w, map[string]string{
		"pay_address": resp.PayAddress,
		"payment_id":  resp.PaymentId,
		"order_id":    orderID,
	}, http.StatusOK)
}

// WebhookHandler handles incoming NOWPayments IPNs
func (h *PaymentHandler) WebhookHandler(w http.ResponseWriter, r *http.Request) {
	h.paymentService.HandleIPN(w, r, func(ctx context.Context, orderID, status string, actuallyPaid, expectedAmount float64) error {
		// Verify payment amount matches expected (allow 1% tolerance for conversion)
		if actuallyPaid < expectedAmount*0.99 {
			slog.ErrorContext(ctx, "payment_amount_mismatch",
				slog.Float64("expected", expectedAmount),
				slog.Float64("actually_paid", actuallyPaid),
				slog.String("order_id", orderID),
			)
			return fmt.Errorf("payment amount mismatch")
		}

		// Use atomic update to prevent race conditions
		updated, err := h.paymentRepo.UpdatePaymentStatusAtomic(orderID, status, []string{"created", "waiting", "confirming", "sending"})
		if err != nil {
			return err
		}

		if !updated && (status == "finished" || status == "confirmed") {
			slog.InfoContext(ctx, "payment_already_processed", slog.String("order_id", orderID))
		}

		return nil
	})
}
