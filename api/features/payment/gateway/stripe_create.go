package payment_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	stripe "github.com/stripe/stripe-go/v82"
)

func (g *StripePaymentGatewayAdapter) Create(ctx context.Context, input CreateInput) (string, error) {
	params := &stripe.PaymentIntentCreateParams{
		Amount:   new(int64(input.AmountCents)), //nolint:gosec // prices in cents are far below the limit
		Currency: &input.Currency,
		Customer: &input.CustomerID,
		AutomaticPaymentMethods: &stripe.PaymentIntentCreateAutomaticPaymentMethodsParams{
			Enabled:        new(true),
			AllowRedirects: stripe.String("never"),
		},
		Metadata: map[string]string{
			"subscription_id": input.SubscriptionID,
			"tenant_id":       input.TenantID,
		},
	}
	params.SetIdempotencyKey(input.SubscriptionID)

	intent, err := g.sc.V1PaymentIntents.Create(ctx, params)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errs.ErrStripePaymentCreateFailed, safeError(err))
	}

	return intent.ID, nil
}
