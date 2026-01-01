package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaxCreditsConstant(t *testing.T) {
	assert.Equal(t, uint(10000), MaxCredits, "MaxCredits should be 10000")
}

func TestPaymentModel_Fields(t *testing.T) {
	payment := Payment{}

	assert.NotNil(t, payment.ID)
	assert.Equal(t, "", payment.OrderID)
	assert.Equal(t, "", payment.Status)
	assert.Equal(t, float64(0), payment.Amount)
	assert.Equal(t, "", payment.Currency)
	assert.Equal(t, 0, payment.CreditsAwarded)
}

func TestProcessedWebhook_Fields(t *testing.T) {
	webhook := ProcessedWebhook{}

	assert.NotNil(t, webhook.ID)
	assert.Equal(t, "", webhook.SignatureHash)
	assert.Equal(t, "", webhook.OrderID)
}

func TestCreditTransaction_Fields(t *testing.T) {
	tx := CreditTransaction{}

	assert.NotNil(t, tx.ID)
	assert.Equal(t, 0, tx.Amount)
	assert.Equal(t, "", tx.Type)
	assert.Equal(t, "", tx.ReferenceID)
	assert.Equal(t, 0, tx.BalanceAfter)
}

func TestCreditTransactionTypes(t *testing.T) {
	validTypes := []string{"purchase", "usage", "refund"}

	for _, txType := range validTypes {
		t.Run("Type_"+txType, func(t *testing.T) {
			tx := CreditTransaction{
				Type: txType,
			}
			assert.Equal(t, txType, tx.Type)
		})
	}
}

func TestUserCreditsField(t *testing.T) {
	user := User{
		Credits: 100,
	}

	assert.Equal(t, uint(100), user.Credits)
}

func TestUserCreditsDefaultValue(t *testing.T) {
	user := User{}
	assert.Equal(t, uint(0), user.Credits, "Default credits should be 0")
}
