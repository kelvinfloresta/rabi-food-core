package payment_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	stripe "github.com/stripe/stripe-go/v82"
)

func (g *StripePaymentGatewayAdapter) CreateCustomer(ctx context.Context, input CreateCustomerInput) (string, error) {
	params := &stripe.CustomerCreateParams{
		Email: stripe.String(input.UserEmail),
		Name:  stripe.String(input.UserName),
		Metadata: map[string]string{
			"user_id": input.UserID,
		},
	}
	params.SetIdempotencyKey("customer-" + input.UserID)

	customer, err := g.sc.V1Customers.Create(ctx, params)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errs.ErrStripeCustomerCreateFailed, safeError(err))
	}

	return customer.ID, nil
}
