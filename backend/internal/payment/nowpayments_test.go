package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewService(t *testing.T) {
	apiKey := "test-api-key"
	ipnSecret := "test-ipn-secret"

	service := NewService(apiKey, ipnSecret)

	assert.NotNil(t, service)
	assert.Equal(t, apiKey, service.apiKey)
	assert.Equal(t, ipnSecret, service.ipnSecret)
	assert.NotNil(t, service.client)
}

func TestService_VerifySignature(t *testing.T) {
	ipnSecret := "test-secret-key"
	service := NewService("api-key", ipnSecret)

	tests := []struct {
		name      string
		body      map[string]interface{}
		validSig  bool
	}{
		{
			name: "Valid signature",
			body: map[string]interface{}{
				"payment_id":     "12345",
				"order_id":       "ord_abc123",
				"payment_status": "finished",
				"price_amount":   5.0,
			},
			validSig: true,
		},
		{
			name: "Empty body",
			body: map[string]interface{}{},
			validSig: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, _ := json.Marshal(tt.body)

			var signature string
			if tt.validSig {
				signature = generateValidSignature(tt.body, ipnSecret)
			} else {
				signature = "invalid-signature"
			}

			result := service.verifySignature(bodyBytes, signature)
			assert.Equal(t, tt.validSig, result)
		})
	}
}

func TestService_VerifySignature_Invalid(t *testing.T) {
	service := NewService("api-key", "secret")

	body := map[string]interface{}{
		"payment_id": "12345",
		"order_id":   "ord_abc123",
	}
	bodyBytes, _ := json.Marshal(body)

	result := service.verifySignature(bodyBytes, "wrong-signature")
	assert.False(t, result, "Invalid signature should return false")
}

func TestService_VerifySignature_MalformedJSON(t *testing.T) {
	service := NewService("api-key", "secret")

	result := service.verifySignature([]byte("not valid json"), "some-signature")
	assert.False(t, result, "Malformed JSON should return false")
}

func TestHandleIPN_MissingSignature(t *testing.T) {
	service := NewService("api-key", "secret")

	body := map[string]interface{}{
		"payment_id":     "12345",
		"order_id":       "ord_abc123",
		"payment_status": "finished",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	callbackCalled := false
	service.HandleIPN(rr, req, func(ctx context.Context, orderID, status string, actuallyPaid, expectedAmount float64, signature string) error {
		callbackCalled = true
		return nil
	})

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	assert.False(t, callbackCalled, "Callback should not be called without signature")
}

func TestHandleIPN_InvalidSignature(t *testing.T) {
	service := NewService("api-key", "secret")

	body := map[string]interface{}{
		"payment_id":     "12345",
		"order_id":       "ord_abc123",
		"payment_status": "finished",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-nowpayments-sig", "invalid-signature")

	rr := httptest.NewRecorder()

	callbackCalled := false
	service.HandleIPN(rr, req, func(ctx context.Context, orderID, status string, actuallyPaid, expectedAmount float64, signature string) error {
		callbackCalled = true
		return nil
	})

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	assert.False(t, callbackCalled, "Callback should not be called with invalid signature")
}

func TestHandleIPN_ValidSignature(t *testing.T) {
	ipnSecret := "test-secret"
	service := NewService("api-key", ipnSecret)

	body := map[string]interface{}{
		"payment_id":     float64(12345),
		"order_id":       "ord_abc123",
		"payment_status": "finished",
		"price_amount":   float64(5),
		"actually_paid":  float64(5),
	}
	bodyBytes, _ := json.Marshal(body)
	signature := generateValidSignature(body, ipnSecret)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-nowpayments-sig", signature)

	rr := httptest.NewRecorder()

	var capturedOrderID, capturedStatus, capturedSignature string
	var capturedActuallyPaid, capturedExpectedAmount float64

	service.HandleIPN(rr, req, func(ctx context.Context, orderID, status string, actuallyPaid, expectedAmount float64, sig string) error {
		capturedOrderID = orderID
		capturedStatus = status
		capturedActuallyPaid = actuallyPaid
		capturedExpectedAmount = expectedAmount
		capturedSignature = sig
		return nil
	})

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "ord_abc123", capturedOrderID)
	assert.Equal(t, "finished", capturedStatus)
	assert.Equal(t, float64(5), capturedActuallyPaid)
	assert.Equal(t, float64(5), capturedExpectedAmount)
	assert.Equal(t, signature, capturedSignature)
}

func TestHandleIPN_CallbackError(t *testing.T) {
	ipnSecret := "test-secret"
	service := NewService("api-key", ipnSecret)

	body := map[string]interface{}{
		"payment_id":     float64(12345),
		"order_id":       "ord_abc123",
		"payment_status": "finished",
		"price_amount":   float64(5),
	}
	bodyBytes, _ := json.Marshal(body)
	signature := generateValidSignature(body, ipnSecret)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-nowpayments-sig", signature)

	rr := httptest.NewRecorder()

	service.HandleIPN(rr, req, func(ctx context.Context, orderID, status string, actuallyPaid, expectedAmount float64, sig string) error {
		return fmt.Errorf("callback error")
	})

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}

func TestHandleIPN_MalformedJSON(t *testing.T) {
	service := NewService("api-key", "secret")

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-nowpayments-sig", "some-sig")

	rr := httptest.NewRecorder()

	service.HandleIPN(rr, req, func(ctx context.Context, orderID, status string, actuallyPaid, expectedAmount float64, sig string) error {
		return nil
	})

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestHandleIPN_ExtractsReallyPaid(t *testing.T) {
	ipnSecret := "test-secret"
	service := NewService("api-key", ipnSecret)

	body := map[string]interface{}{
		"payment_id":     float64(12345),
		"order_id":       "ord_abc123",
		"payment_status": "finished",
		"price_amount":   float64(10),
		"really_paid":    float64(9.95),
	}
	bodyBytes, _ := json.Marshal(body)
	signature := generateValidSignature(body, ipnSecret)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-nowpayments-sig", signature)

	rr := httptest.NewRecorder()

	var capturedActuallyPaid float64
	service.HandleIPN(rr, req, func(ctx context.Context, orderID, status string, actuallyPaid, expectedAmount float64, sig string) error {
		capturedActuallyPaid = actuallyPaid
		return nil
	})

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, float64(9.95), capturedActuallyPaid, "Should extract really_paid value")
}

func TestHandleIPN_PaymentStatuses(t *testing.T) {
	statuses := []string{"waiting", "confirming", "confirmed", "sending", "finished", "failed", "refunded", "expired"}

	for _, status := range statuses {
		t.Run("Status_"+status, func(t *testing.T) {
			ipnSecret := "test-secret"
			service := NewService("api-key", ipnSecret)

			body := map[string]interface{}{
				"payment_id":     float64(12345),
				"order_id":       "ord_abc123",
				"payment_status": status,
				"price_amount":   float64(5),
			}
			bodyBytes, _ := json.Marshal(body)
			signature := generateValidSignature(body, ipnSecret)

			req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("x-nowpayments-sig", signature)

			rr := httptest.NewRecorder()

			var capturedStatus string
			service.HandleIPN(rr, req, func(ctx context.Context, orderID, st string, actuallyPaid, expectedAmount float64, sig string) error {
				capturedStatus = st
				return nil
			})

			assert.Equal(t, http.StatusOK, rr.Code)
			assert.Equal(t, status, capturedStatus)
		})
	}
}

func generateValidSignature(body map[string]interface{}, secret string) string {
	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for i, k := range keys {
		if i > 0 {
			sb.WriteString("&")
		}
		val := body[k]
		valStr := fmt.Sprintf("%v", val)
		sb.WriteString(fmt.Sprintf("%s=%s", k, valStr))
	}

	payload := sb.String()
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
