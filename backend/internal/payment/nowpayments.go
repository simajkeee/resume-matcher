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
	nowPaymentsProductionURL = "https://api.nowpayments.io/v1"
	nowPaymentsSandboxURL    = "https://api-sandbox.nowpayments.io/v1"
)

var ErrPaymentProviderError = errors.New("payment provider error")

// Service handles payment operations
type Service struct {
	apiKey    string
	ipnSecret string
	apiURL    string
	client    *http.Client
}

// NewService creates a new NOWPayments service
// Set NOWPAYMENTS_SANDBOX=true to use the sandbox environment
func NewService(apiKey, ipnSecret string) *Service {
	apiURL := nowPaymentsProductionURL
	if os.Getenv("NOWPAYMENTS_SANDBOX") == "true" {
		apiURL = nowPaymentsSandboxURL
		slog.Info("nowpayments_using_sandbox", slog.String("api_url", apiURL))
	}

	return &Service{
		apiKey:    apiKey,
		ipnSecret: ipnSecret,
		apiURL:    apiURL,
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

// CreatePayment generates a payment link/invoice for USDT TRC-20
func (s *Service) CreatePayment(ctx context.Context, amount float64, orderID string) (*PaymentResponse, error) {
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
		PriceCurrency:  "usd",
		PayCurrency:    "usdttrc20",
		OrderId:        orderID,
		IpnCallbackUrl: ipnCallbackUrl,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/payment", s.apiURL), bytes.NewBuffer(bodyBytes))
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

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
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

// InvoiceRequest represents the create invoice parameters
type InvoiceRequest struct {
	PriceAmount      float64 `json:"price_amount"`
	PriceCurrency    string  `json:"price_currency"`
	PayCurrency      string  `json:"pay_currency,omitempty"`
	OrderId          string  `json:"order_id"`
	OrderDescription string  `json:"order_description,omitempty"`
	IpnCallbackUrl   string  `json:"ipn_callback_url,omitempty"`
	SuccessUrl       string  `json:"success_url,omitempty"`
	CancelUrl        string  `json:"cancel_url,omitempty"`
}

// InvoiceResponse represents the response from create invoice
type InvoiceResponse struct {
	Id            string      `json:"id"`
	TokenId       string      `json:"token_id"`
	OrderId       string      `json:"order_id"`
	PriceAmount   json.Number `json:"price_amount"`
	PriceCurrency string      `json:"price_currency"`
	PayCurrency   string      `json:"pay_currency"`
	InvoiceUrl    string      `json:"invoice_url"`
	CreatedAt     string      `json:"created_at"`
	UpdatedAt     string      `json:"updated_at"`
}

// CreateInvoice generates a hosted payment page for USDT TRC-20
func (s *Service) CreateInvoice(ctx context.Context, amount float64, orderID string) (*InvoiceResponse, error) {
	ipnCallbackUrl := ""
	successUrl := ""
	cancelUrl := ""
	host := os.Getenv("HOST")
	frontendUrl := os.Getenv("FRONTEND_URL")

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

	if frontendUrl != "" {
		successUrl = strings.TrimRight(frontendUrl, "/") + "/payment/success"
		cancelUrl = strings.TrimRight(frontendUrl, "/") + "/payment/cancel"
	}

	reqBody := InvoiceRequest{
		PriceAmount:    amount,
		PriceCurrency:  "usd",
		PayCurrency:    "usdttrc20",
		OrderId:        orderID,
		IpnCallbackUrl: ipnCallbackUrl,
		SuccessUrl:     successUrl,
		CancelUrl:      cancelUrl,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/invoice", s.apiURL), bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("x-api-key", s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		logger.Error(ctx, "invoice_creation_failed", err, slog.String("order_id", orderID))
		return nil, ErrPaymentProviderError
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		logger.Error(ctx, "invoice_creation_api_error",
			errors.New("api error"),
			slog.Int("status", resp.StatusCode),
			slog.String("response", string(body)),
			slog.String("order_id", orderID),
		)
		return nil, ErrPaymentProviderError
	}

	var invoiceResponse InvoiceResponse
	if err := json.NewDecoder(resp.Body).Decode(&invoiceResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	slog.InfoContext(ctx, "invoice_created",
		slog.String("order_id", orderID),
		slog.String("invoice_url", invoiceResponse.InvoiceUrl),
	)

	return &invoiceResponse, nil
}

// MinAmountResponse represents the response from min-amount API
type MinAmountResponse struct {
	CurrencyFrom   string  `json:"currency_from"`
	CurrencyTo     string  `json:"currency_to"`
	MinAmount      float64 `json:"min_amount"`
	FiatEquivalent float64 `json:"fiat_equivalent,omitempty"`
}

// GetMinAmount retrieves the minimum payment amount for a currency pair
func (s *Service) GetMinAmount(ctx context.Context, currencyFrom, currencyTo string) (*MinAmountResponse, error) {
	url := fmt.Sprintf("%s/min-amount?currency_from=%s&currency_to=%s", s.apiURL, currencyFrom, currencyTo)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("x-api-key", s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		logger.Error(ctx, "min_amount_request_failed", err)
		return nil, ErrPaymentProviderError
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Error(ctx, "min_amount_api_error",
			errors.New("api error"),
			slog.Int("status", resp.StatusCode),
			slog.String("response", string(body)),
		)
		return nil, ErrPaymentProviderError
	}

	var minAmountResp MinAmountResponse
	if err := json.NewDecoder(resp.Body).Decode(&minAmountResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	slog.InfoContext(ctx, "min_amount_fetched",
		slog.String("currency_from", currencyFrom),
		slog.String("currency_to", currencyTo),
		slog.Float64("min_amount", minAmountResp.MinAmount),
	)

	return &minAmountResp, nil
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
// updateStatus callback receives: ctx, orderID, status, actuallyPaid, expectedAmount, signature
func (s *Service) HandleIPN(w http.ResponseWriter, r *http.Request, updateStatus func(context.Context, string, string, float64, float64, string) error) {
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
		err = updateStatus(ctx, orderID, paymentStatus, actuallyPaid, expectedAmount, signature)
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

// verifySignature verifies NOWPayments IPN signature using HMAC-SHA512
// According to NOWPayments docs, the signature is computed on sorted JSON body
func (s *Service) verifySignature(body []byte, signature string) bool {
	var params map[string]interface{}
	if err := json.Unmarshal(body, &params); err != nil {
		return false
	}

	sortedJSON := sortedJSONString(params)

	mac := hmac.New(sha512.New, []byte(s.ipnSecret))
	mac.Write([]byte(sortedJSON))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(strings.ToLower(expectedSig)), []byte(strings.ToLower(signature)))
}

// sortedJSONString creates a JSON string with keys sorted alphabetically
func sortedJSONString(data map[string]interface{}) string {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	result := "{"
	for i, k := range keys {
		if i > 0 {
			result += ","
		}
		valBytes, _ := json.Marshal(data[k])
		result += fmt.Sprintf("\"%s\":%s", k, string(valBytes))
	}
	result += "}"

	return result
}
