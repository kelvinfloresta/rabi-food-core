package payment_gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	stripe "github.com/stripe/stripe-go/v82"
)

func (g *StripePaymentGatewayAdapter) ConfirmOffSession(
	ctx context.Context, input ConfirmOffSessionInput,
) (ConfirmOffSessionOutput, error) {
	// off_session: the customer is not there, and the card was set up for it (a merchant-initiated transaction,
	// which banks rarely ask to authenticate).
	intent, err := g.sc.V1PaymentIntents.Confirm(ctx, input.PaymentIntentID, &stripe.PaymentIntentConfirmParams{
		PaymentMethod: &input.PaymentMethodID,
		OffSession:    new(true),
	})
	if paid, ok := paidBefore(err); ok {
		return ConfirmOffSessionOutput{Status: string(paid.Status)}, nil
	}
	if err != nil {
		return ConfirmOffSessionOutput{}, confirmError(err)
	}

	return ConfirmOffSessionOutput{Status: string(intent.Status)}, nil
}

// paidBefore is the charge a repeated confirmation (a retried attempt whose answer was lost) found already paid:
// the answer is the same as the first confirmation's, not an error.
func paidBefore(err error) (*stripe.PaymentIntent, bool) {
	stripeErr, ok := errors.AsType[*stripe.Error](err)
	if !ok || stripeErr.Code != stripe.ErrorCodePaymentIntentUnexpectedState || stripeErr.PaymentIntent == nil {
		return nil, false
	}

	return stripeErr.PaymentIntent, stripeErr.PaymentIntent.Status == stripe.PaymentIntentStatusSucceeded
}

func confirmError(err error) error {
	stripeErr, ok := errors.AsType[*stripe.Error](err)
	if !ok {
		return fmt.Errorf("%w: %w", errs.ErrStripePaymentConfirmFailed, safeError(err))
	}

	if stripeErr.Type == stripe.ErrorTypeCard {
		return cardError(stripeErr, err)
	}

	// The charge was cancelled, or is still processing, in the meantime (a paid one is not an error: paidBefore).
	if stripeErr.Code == stripe.ErrorCodePaymentIntentUnexpectedState {
		return fmt.Errorf("%w: %w", errs.ErrPaymentAlreadyProcessed, safeError(err))
	}

	return fmt.Errorf("%w: %w", errs.ErrStripePaymentConfirmFailed, safeError(err))
}

// cardError is a card the bank refused. The decline code stays in the log only: Stripe advises against telling
// the customer some of them (e.g. stolen_card), so the response carries just the code of the error.
func cardError(stripeErr *stripe.Error, err error) error {
	if stripeErr.Code == stripe.ErrorCodeAuthenticationRequired {
		return fmt.Errorf("%w: %w", errs.ErrPaymentAuthenticationRequired, safeError(err))
	}

	return fmt.Errorf("%w: %w", errs.ErrPaymentDeclined, safeError(err))
}
