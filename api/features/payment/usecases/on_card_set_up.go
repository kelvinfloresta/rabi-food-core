package payment_usecases

import (
	"context"
	"errors"
	"time"

	g "github.com/Rabi-IT/rabi-food-core/features/payment/gateway"
	subscription_usecases "github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
)

type OnCardSetUpInput struct {
	SubscriptionID  string
	UserID          string
	PaymentMethodID string
	// Now is when the first charge attempt is due.
	Now time.Time
}

// OnCardSetUp records a card the client finished setting up, after the bank's authentication, and queues the
// charge of the subscription it was set up for.
func (c *PaymentCase) OnCardSetUp(ctx context.Context, in OnCardSetUpInput) error {
	wd := logger.GetWideEvent(ctx)
	wd.SetSubscriptionID(in.SubscriptionID)

	err := c.profiles.Upsert(ctx, g.UpsertInput{
		UserID:                  in.UserID,
		ProviderPaymentMethodID: &in.PaymentMethodID,
	})
	if err != nil {
		return err
	}

	err = c.subscriptionCase.QueueCharge(ctx, subscription_usecases.QueueChargeInput{
		SubscriptionID: in.SubscriptionID,
		Now:            in.Now,
	})
	// The card is saved, and sending the event again would not make the subscription payable: the provider must
	// not retry (an error here answers the webhook with a retry). The log records why nothing was queued.
	if errors.Is(err, errs.ErrSubscriptionNotFound) || errors.Is(err, errs.ErrSubscriptionNotPayable) {
		wd.TrackPaymentNonFatalError(err)

		return nil
	}

	return err
}
