package handlers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"resume-matcher/internal/middleware"
	"resume-matcher/internal/models"
	"resume-matcher/internal/payment"
)

const (
	MinPaymentAmount = 10.0
	MaxPaymentAmount = 10000.0
)

// PaymentHandler handles payment-related requests
type PaymentHandler struct {
	paymentService *payment.Service
	paymentRepo    models.PaymentRepository
	userRepo       models.UserRepository
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(service *payment.Service, paymentRepo models.PaymentRepository, userRepo models.UserRepository) *PaymentHandler {
	return &PaymentHandler{
		paymentService: service,
		paymentRepo:    paymentRepo,
		userRepo:       userRepo,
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
	ctx := r.Context()

	userID, ok := middleware.GetUserID(r)
	if !ok {
		slog.WarnContext(ctx, "payment_create_unauthorized")
		sendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	slog.InfoContext(ctx, "payment_create_started",
		slog.String("user_id", userID.String()),
	)

	var req PaymentCreateRequest
	if !decodeJSON(w, r, &req) {
		slog.WarnContext(ctx, "payment_create_invalid_json",
			slog.String("user_id", userID.String()),
		)
		return
	}

	// Validate amount bounds
	if req.Amount < MinPaymentAmount || req.Amount > MaxPaymentAmount {
		slog.WarnContext(ctx, "payment_create_invalid_amount",
			slog.String("user_id", userID.String()),
			slog.Float64("amount", req.Amount),
		)
		sendErrorResponse(w, http.StatusBadRequest,
			fmt.Sprintf("Amount must be between $%.2f and $%.2f", MinPaymentAmount, MaxPaymentAmount))
		return
	}

	// Only USDT TRC-20 is supported
	currency := strings.ToLower(strings.TrimSpace(req.Currency))
	if currency != "usdttrc20" {
		slog.WarnContext(ctx, "payment_create_invalid_currency",
			slog.String("user_id", userID.String()),
			slog.String("currency", req.Currency),
		)
		sendErrorResponse(w, http.StatusBadRequest, "Only USDT TRC-20 is supported")
		return
	}

	// Generate secure Order ID
	orderID := generateSecureOrderID(userID.String()[:8])

	slog.InfoContext(ctx, "payment_calling_provider",
		slog.String("user_id", userID.String()),
		slog.String("order_id", orderID),
		slog.Float64("amount", req.Amount),
		slog.String("currency", currency),
	)

	// Call NOWPayments Invoice API
	resp, err := h.paymentService.CreateInvoice(ctx, req.Amount, orderID)
	if err != nil {
		slog.ErrorContext(ctx, "invoice_provider_failed",
			slog.String("user_id", userID.String()),
			slog.String("order_id", orderID),
			slog.Any("error", err),
		)
		sendErrorResponse(w, http.StatusInternalServerError, "Payment service temporarily unavailable")
		return
	}

	slog.InfoContext(ctx, "invoice_provider_success",
		slog.String("order_id", orderID),
		slog.String("invoice_id", resp.Id),
		slog.String("invoice_url", resp.InvoiceUrl),
	)

	// Save to DB
	_, err = h.paymentRepo.CreatePayment(userID, orderID, req.Amount, currency, resp.Id)
	if err != nil {
		slog.ErrorContext(ctx, "payment_db_create_failed",
			slog.String("user_id", userID.String()),
			slog.String("order_id", orderID),
			slog.Any("error", err),
		)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to record payment")
		return
	}

	slog.InfoContext(ctx, "payment_created_successfully",
		slog.String("user_id", userID.String()),
		slog.String("order_id", orderID),
		slog.Float64("amount", req.Amount),
		slog.String("currency", currency),
		slog.Uint64("expected_credits", uint64(calculateCredits(req.Amount))),
	)

	sendSuccessResponse(w, map[string]string{
		"invoice_url": resp.InvoiceUrl,
		"invoice_id":  resp.Id,
		"order_id":    orderID,
	}, http.StatusOK)
}

// GetMinAmountHandler returns the minimum payment amount for a currency
func (h *PaymentHandler) GetMinAmountHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currencyFrom := r.URL.Query().Get("currency_from")
	currencyTo := r.URL.Query().Get("currency_to")

	if currencyFrom == "" {
		currencyFrom = "usdttrc20"
	}
	if currencyTo == "" {
		currencyTo = "usdttrc20"
	}

	slog.InfoContext(ctx, "min_amount_request",
		slog.String("currency_from", currencyFrom),
		slog.String("currency_to", currencyTo),
	)

	resp, err := h.paymentService.GetMinAmount(ctx, currencyFrom, currencyTo)
	if err != nil {
		slog.ErrorContext(ctx, "min_amount_failed",
			slog.Any("error", err),
		)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to get minimum amount")
		return
	}

	sendSuccessResponse(w, resp, http.StatusOK)
}

// calculateCredits returns credits based on pricing tiers with bonuses:
// $10 = 26 tokens (20 base + 6 bonus), $20 = 56 tokens (40 base + 16 bonus)
func calculateCredits(amount float64) uint {
	switch {
	case amount >= 20.0:
		return 56
	case amount >= 10.0:
		return 26
	default:
		return 0
	}
}

// WebhookHandler handles incoming NOWPayments IPNs
func (h *PaymentHandler) WebhookHandler(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "webhook_received",
		slog.String("remote_addr", r.RemoteAddr),
		slog.String("user_agent", r.UserAgent()),
	)

	h.paymentService.HandleIPN(w, r, func(ctx context.Context, orderID, status string, actuallyPaid, expectedAmount float64, signature string) error {
		slog.InfoContext(ctx, "webhook_processing",
			slog.String("order_id", orderID),
			slog.String("status", status),
			slog.Float64("actually_paid", actuallyPaid),
			slog.Float64("expected_amount", expectedAmount),
		)

		// Check for replay attack using signature hash
		sigHash := fmt.Sprintf("%x", sha256.Sum256([]byte(signature)))
		processed, err := h.paymentRepo.IsWebhookProcessed(sigHash)
		if err != nil {
			slog.ErrorContext(ctx, "webhook_dedup_check_failed",
				slog.String("order_id", orderID),
				slog.Any("error", err),
			)
			return err
		}
		if processed {
			slog.WarnContext(ctx, "webhook_replay_detected",
				slog.String("order_id", orderID),
				slog.String("sig_hash", sigHash[:16]),
			)
			return nil
		}

		// Mark webhook as processed immediately to prevent concurrent processing
		if err := h.paymentRepo.MarkWebhookProcessed(sigHash, orderID); err != nil {
			slog.ErrorContext(ctx, "webhook_mark_processed_failed",
				slog.String("order_id", orderID),
				slog.Any("error", err),
			)
			return err
		}

		slog.InfoContext(ctx, "webhook_marked_processed",
			slog.String("order_id", orderID),
		)

		// Verify payment amount matches expected (allow 1% tolerance for conversion)
		// Skip this check in sandbox mode as test payments return 0 for actually_paid
		isSandbox := os.Getenv("NOWPAYMENTS_SANDBOX") == "true"
		if !isSandbox && actuallyPaid < expectedAmount*0.99 {
			slog.ErrorContext(ctx, "payment_amount_mismatch",
				slog.String("order_id", orderID),
				slog.Float64("expected", expectedAmount),
				slog.Float64("actually_paid", actuallyPaid),
				slog.Float64("difference_percent", (expectedAmount-actuallyPaid)/expectedAmount*100),
			)
			return fmt.Errorf("payment amount mismatch")
		}

		// Use atomic update to prevent race conditions
		updated, err := h.paymentRepo.UpdatePaymentStatusAtomic(orderID, status, []string{"created", "waiting", "confirming", "sending"})
		if err != nil {
			slog.ErrorContext(ctx, "webhook_status_update_failed",
				slog.String("order_id", orderID),
				slog.String("status", status),
				slog.Any("error", err),
			)
			return err
		}

		slog.InfoContext(ctx, "webhook_status_updated",
			slog.String("order_id", orderID),
			slog.String("status", status),
			slog.Bool("updated", updated),
		)

		if !updated && (status == "finished" || status == "confirmed") {
			slog.InfoContext(ctx, "payment_already_processed",
				slog.String("order_id", orderID),
				slog.String("status", status),
			)
			return nil
		}

		// If payment is successful, add credits
		if status == "finished" || status == "confirmed" {
			paymentRecord, err := h.paymentRepo.GetPaymentByOrderID(orderID)
			if err != nil {
				slog.ErrorContext(ctx, "webhook_get_payment_failed",
					slog.String("order_id", orderID),
					slog.Any("error", err),
				)
				return nil
			}

			creditsToAdd := calculateCredits(expectedAmount)

			slog.InfoContext(ctx, "webhook_adding_credits",
				slog.String("order_id", orderID),
				slog.String("user_id", paymentRecord.UserID.String()),
				slog.Uint64("credits_to_add", uint64(creditsToAdd)),
				slog.Float64("payment_amount", expectedAmount),
			)

			if creditsToAdd > 0 {
				newBalance, err := h.userRepo.AddCredits(paymentRecord.UserID, creditsToAdd)
				if err != nil {
					slog.ErrorContext(ctx, "webhook_add_credits_failed",
						slog.String("order_id", orderID),
						slog.String("user_id", paymentRecord.UserID.String()),
						slog.Any("error", err),
					)
				} else {
					// Record credits awarded on payment
					if err := h.paymentRepo.UpdatePaymentCreditsAwarded(orderID, int(creditsToAdd)); err != nil {
						slog.ErrorContext(ctx, "webhook_update_credits_awarded_failed",
							slog.String("order_id", orderID),
							slog.Any("error", err),
						)
					}

					// Create audit log entry
					if err := h.paymentRepo.CreateCreditTransaction(
						paymentRecord.UserID,
						int(creditsToAdd),
						"purchase",
						orderID,
						fmt.Sprintf("Payment of $%.2f", expectedAmount),
						int(newBalance),
					); err != nil {
						slog.ErrorContext(ctx, "webhook_create_transaction_failed",
							slog.String("order_id", orderID),
							slog.Any("error", err),
						)
					}

					slog.InfoContext(ctx, "webhook_credits_added_successfully",
						slog.String("order_id", orderID),
						slog.String("user_id", paymentRecord.UserID.String()),
						slog.Uint64("credits_added", uint64(creditsToAdd)),
						slog.Uint64("new_balance", uint64(newBalance)),
						slog.Float64("payment_amount", expectedAmount),
					)
				}
			} else {
				slog.WarnContext(ctx, "webhook_no_credits_for_amount",
					slog.String("order_id", orderID),
					slog.Float64("amount", expectedAmount),
				)
			}
		}

		slog.InfoContext(ctx, "webhook_completed",
			slog.String("order_id", orderID),
			slog.String("status", status),
		)

		return nil
	})
}
