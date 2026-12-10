//nolint:testpackage // safeError is not exported
package payment_gateway

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v82"
)

func Test_SafeError(t *testing.T) {
	cause := &stripe.Error{
		Code:          stripe.ErrorCodePaymentIntentUnexpectedState,
		RequestID:     "req_1",
		PaymentIntent: &stripe.PaymentIntent{ClientSecret: "pi_1_secret_2", ReceiptEmail: "customer@example.com"},
	}

	err := safeError(cause)

	assert.Contains(t, err.Error(), "payment_intent_unexpected_state")
	assert.Contains(t, err.Error(), "req_1")
	assert.NotContains(t, err.Error(), "pi_1_secret_2")
	assert.NotContains(t, err.Error(), "customer@example.com")
	require.ErrorIs(t, err, cause)
}
