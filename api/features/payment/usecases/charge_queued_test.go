//nolint:testpackage // chargeResult is not exported
package payment_usecases

import (
	"errors"
	"fmt"
	"testing"
	"time"

	subscription_gateway "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ChargeResult(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	temporary := fmt.Errorf("%w: timeout", errs.ErrStripePaymentConfirmFailed)
	temporaryCode := errs.ErrStripePaymentConfirmFailed.Code

	tests := []struct {
		name     string
		attempts uint8
		err      error
		wait     time.Duration // 0: out of the queue
		code     string
	}{
		{"charged", 1, nil, 0, ""},
		{"temporary failure, first attempt", 1, temporary, chargeFirstRetry, temporaryCode},
		{"temporary failure waits twice as long each time", 3, temporary, 4 * chargeFirstRetry, temporaryCode},
		{"temporary failure waits at most an hour", 7, temporary, chargeMaxRetry, temporaryCode},
		{"temporary failure after the last attempt", chargeMaxAttempts, temporary, 0, temporaryCode},
		{"declined", 1, fmt.Errorf("%w: card", errs.ErrPaymentDeclined), 0, errs.ErrPaymentDeclined.Code},
		{"authentication required", 1, fmt.Errorf("%w: 3ds", errs.ErrPaymentAuthenticationRequired), 0,
			errs.ErrPaymentAuthenticationRequired.Code},
		{"no saved card", 1, errs.ErrNoPaymentMethod, 0, errs.ErrNoPaymentMethod.Code},
		{"unexpected error", 1, errors.New("boom"), chargeFirstRetry, errs.ErrInternal.Code},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			charge := subscription_gateway.ClaimChargesOutput{ID: "sub-1", ChargeAttempts: tt.attempts}

			result := chargeResult(charge, tt.err, now)

			assert.Equal(t, "sub-1", result.SubscriptionID)
			assert.Equal(t, tt.code, result.Error)
			if tt.wait == 0 {
				assert.Nil(t, result.NextChargeAt)

				return
			}
			require.NotNil(t, result.NextChargeAt)
			assert.Equal(t, now.Add(tt.wait), *result.NextChargeAt)
		})
	}
}
