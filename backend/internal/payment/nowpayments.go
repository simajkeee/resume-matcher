package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"resume-matcher/internal/logger"
)

const (
	nowPaymentsAPIURL = "https://api.nowpayments.io/v1"
)

var ErrPaymentProviderError = errors.New("payment provider error")

// Service handles payment operations
type Service struct {
	apiKey    string
	ipnSecret string
	client    *http.Client
}

// NewService creates a new NOWPayments service
func NewService(apiKey, ipnSecret string) *Service {
	return &Service{
		apiKey:    apiKey,
		ipnSecret: ipnSecret,
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					MinVersion: tls.VersionTLS12,
				},
			},
		},
	}
}

// PaymentRequest represents the create payment parameters
type PaymentRequest struct {
	PriceAmount      float64 `json:"price_amount"`
	PriceCurrency    string  `json:"price_currency"`
	PayCurrency      string  `json:"pay_currency"`
	Ip               string  `json:"ip,omitempty"`
	OrderId          string  `json:"order_id"`
	OrderDescription string  `json:"order_description,omitempty"`
	IpnCallbackUrl   string  `json:"ipn_callback_url,omitempty"`
	SuccessUrl       string  `json:"success_url,omitempty"`
	CancelUrl        string  `json:"cancel_url,omitempty"`
}

// PaymentResponse represents the response from create payment
type PaymentResponse struct {
	PaymentId        string  `json:"payment_id"`
	PaymentStatus    string  `json:"payment_status"`
	PayAddress       string  `json:"pay_address"`
	PriceAmount      float64 `json:"price_amount"`
	PriceCurrency    string  `json:"price_currency"`
	PayAmount        float64 `json:"pay_amount"`
	PayCurrency      string  `json:"pay_currency"`
	OrderId          string  `json:"order_id"`
	Ip               string  `json:"ip"`
	CreatedAtt       string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	PurchaseId       string  `json:"purchase_id"`
	SmartContract    string  `json:"smart_contract"`
	Network          string  `json:"network"`
	NetworkPrecision int     `json:"network_precision"`
	TimeLimit        string  `json:"time_limit"`
	BurnRate         string  `json:"burn_rate"`
	Expiration       string  `json:"expiration"`
}

// CreatePayment generates a payment link/invoice
func (s *Service) CreatePayment(ctx context.Context, amount float64, currency, orderID string) (*PaymentResponse, error) {
	ipnCallbackUrl := ""
	host := os.Getenv("HOST")
	if host != "" {
		if !strings.HasPrefix(host, "http") {
			if strings.Contains(host, "localhost") {
				host = "http://" + host
			} else {
				host = "https://" + host
			}
		}
		ipnCallbackUrl = strings.TrimRight(host, "/") + "/api/webhooks/nowpayments"
	}

	reqBody := PaymentRequest{
		PriceAmount:    amount,
		PriceCurrency:  currency,
		PayCurrency:    "usdttrc20",
		OrderId:        orderID,
		IpnCallbackUrl: ipnCallbackUrl,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/payment", nowPaymentsAPIURL), bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("x-api-key", s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		logger.Error(ctx, "payment_creation_failed", err, slog.String("order_id", orderID))
		return nil, ErrPaymentProviderError
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Error(ctx, "payment_creation_api_error",
			errors.New("api error"),
			slog.Int("status", resp.StatusCode),
			slog.String("response", string(body)),
			slog.String("order_id", orderID),
		)
		return nil, ErrPaymentProviderError
	}

	var paymentResponse PaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&paymentResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	slog.InfoContext(ctx, "payment_created",
		slog.String("order_id", orderID),
	)

	return &paymentResponse, nil
}

// IPNRequest represents the incoming webhook data
type IPNRequest struct {
	PaymentId      interface{} `json:"payment_id"`
	PaymentStatus  string      `json:"payment_status"`
	PayAddress     string      `json:"pay_address"`
	PriceAmount    float64     `json:"price_amount"`
	PriceCurrency  string      `json:"price_currency"`
	PayAmount      float64     `json:"pay_amount"`
	PayCurrency    string      `json:"pay_currency"`
	OrderId        string      `json:"order_id"`
	PurchaseId     string      `json:"purchase_id"`
	ReallyPaid     float64     `json:"really_paid"`
	ReallyPaidFiat float64     `json:"really_paid_fiat,omitempty"`
}

// HandleIPN handles the Instant Payment Notification
// updateStatus callback receives: ctx, orderID, status, actuallyPaid, expectedAmount
func (s *Service) HandleIPN(w http.ResponseWriter, r *http.Request, updateStatus func(context.Context, string, string, float64, float64) error) {
	ctx := r.Context()

	// 1. Read Body
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		logger.Error(ctx, "webhook_read_failed", err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	// 2. Extract Signature
	signature := r.Header.Get("x-nowpayments-sig")
	if signature == "" {
		slog.WarnContext(ctx, "webhook_missing_signature")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 3. Verify Signature
	if !s.verifySignature(bodyBytes, signature) {
		slog.WarnContext(ctx, "webhook_signature_invalid")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 4. Parse JSON
	var ipnData map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &ipnData); err != nil {
		logger.Error(ctx, "webhook_json_parse_failed", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	// Extract key fields safely
	paymentID := fmt.Sprintf("%v", ipnData["payment_id"])
	orderID := fmt.Sprintf("%v", ipnData["order_id"])
	paymentStatus := fmt.Sprintf("%v", ipnData["payment_status"])

	// Extract payment amounts for verification
	var actuallyPaid float64
	if val, ok := ipnData["actually_paid"].(float64); ok {
		actuallyPaid = val
	} else if val, ok := ipnData["really_paid"].(float64); ok {
		actuallyPaid = val
	}

	var expectedAmount float64
	if val, ok := ipnData["price_amount"].(float64); ok {
		expectedAmount = val
	}

	slog.InfoContext(ctx, "webhook_received",
		slog.String("payment_id", paymentID),
		slog.String("order_id", orderID),
		slog.String("status", paymentStatus),
	)

	// 5. Update status with amount verification
	if updateStatus != nil {
		err = updateStatus(ctx, orderID, paymentStatus, actuallyPaid, expectedAmount)
		if err != nil {
			logger.Error(ctx, "status_update_failed", err, slog.String("order_id", orderID))
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}
	}

	if paymentStatus == "finished" || paymentStatus == "confirmed" {
		slog.InfoContext(ctx, "payment_confirmed",
			slog.String("order_id", orderID),
		)
	}

	w.WriteHeader(http.StatusOK)
}

// verifySignature sorts params and checks HMAC-SHA512
func (s *Service) verifySignature(body []byte, signature string) bool {
	var params map[string]interface{}
	if err := json.Unmarshal(body, &params); err != nil {
		return false
	}

	// Sort keys
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build string
	var sb strings.Builder
	for i, k := range keys {
		if i > 0 {
			sb.WriteString("&")
		}
		val := params[k]
		valStr := fmt.Sprintf("%v", val)
		sb.WriteString(fmt.Sprintf("%s=%s", k, valStr))
	}

	payload := sb.String()

	// HMAC-SHA512
	mac := hmac.New(sha512.New, []byte(s.ipnSecret))
	mac.Write([]byte(payload))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expectedSig), []byte(signature))
}
