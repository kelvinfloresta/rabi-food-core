package payment_gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	stripe "github.com/stripe/stripe-go/v82"
)

func (g *StripePaymentGatewayAdapter) SetUpCard(ctx context.Context, input SetUpCardInput) (SetUpCardOutput, error) {
	params := &stripe.SetupIntentCreateParams{
		Customer:          &input.CustomerID,
		ConfirmationToken: &input.PaymentToken,
		Confirm:           new(true),
		// The charges come later, from the queue, without the customer: the bank authenticates the card now.
		Usage: stripe.String(string(stripe.SetupIntentUsageOffSession)),
		AutomaticPaymentMethods: &stripe.SetupIntentCreateAutomaticPaymentMethodsParams{
			Enabled:        new(true),
			AllowRedirects: stripe.String("never"),
		},
		// The webhook of a setup the client finishes reads them to save the card and queue the charge.
		Metadata: map[string]string{
			"subscription_id": input.SubscriptionID,
			"user_id":         input.UserID,
		},
	}
	// A token is used once: the same token sent again returns the same setup instead of failing.
	params.SetIdempotencyKey("setup-" + input.PaymentToken)

	setup, err := g.sc.V1SetupIntents.Create(ctx, params)
	if err != nil {
		return SetUpCardOutput{}, setUpCardError(err)
	}

	if setup.Status == stripe.SetupIntentStatusRequiresAction {
		return SetUpCardOutput{Status: string(setup.Status), ClientSecret: setup.ClientSecret}, nil
	}

	if setup.Status != stripe.SetupIntentStatusSucceeded || setup.PaymentMethod == nil {
		return SetUpCardOutput{}, fmt.Errorf("%w: status %s", errs.ErrStripeCardSetupFailed, setup.Status)
	}

	return SetUpCardOutput{Status: string(setup.Status), PaymentMethodID: setup.PaymentMethod.ID}, nil
}

func setUpCardError(err error) error {
	stripeErr, ok := errors.AsType[*stripe.Error](err)
	if ok && stripeErr.Type == stripe.ErrorTypeCard {
		return cardError(stripeErr, err)
	}

	return fmt.Errorf("%w: %w", errs.ErrStripeCardSetupFailed, safeError(err))
}
