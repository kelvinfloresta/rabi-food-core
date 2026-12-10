package payment_usecases

import (
	"context"

	subscription_usecases "github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
)

// OnPaymentReceived passes a payment the provider confirmed to the subscription it paid for. The provider's
// webhook arrives here, in the payment feature, so the subscription never depends on payment.
func (c *PaymentCase) OnPaymentReceived(ctx context.Context, in subscription_usecases.OnPaymentReceivedInput) error {
	return c.subscriptionCase.OnPaymentReceived(ctx, in)
}
