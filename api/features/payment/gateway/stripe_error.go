package payment_gateway

import (
	"errors"
	"fmt"

	stripe "github.com/stripe/stripe-go/v82"
)

// stripeError exists only to keep sensitive data out of the logs. The text of a *stripe.Error is Stripe's whole
// response marshaled as JSON, PaymentIntent included: its client_secret (stripe-go hides it only in its own
// logs, not in Error()) and the customer's personal data (receipt e-mail, shipping name and address, the card's
// billing details). This type prints only the fields that locate the failure, so a field Stripe adds later is
// left out too. The original stays in the chain for errors.As.
type stripeError struct {
	cause *stripe.Error
}

func (e *stripeError) Error() string {
	return fmt.Sprintf("stripe: status=%d type=%s code=%s decline_code=%s param=%s request_id=%s: %s",
		e.cause.HTTPStatusCode, e.cause.Type, e.cause.Code, e.cause.DeclineCode, e.cause.Param, e.cause.RequestID,
		e.cause.Msg)
}

func (e *stripeError) Unwrap() error {
	return e.cause
}

// safeError must wrap every error the Stripe client returns before it leaves the adapter, so no sensitive data
// reaches the logs (see stripeError). Other errors pass unchanged.
func safeError(err error) error {
	cause, ok := errors.AsType[*stripe.Error](err)
	if !ok {
		return err
	}

	return &stripeError{cause: cause}
}
