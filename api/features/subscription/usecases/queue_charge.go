package usecases

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
)

type QueueChargeInput struct {
	SubscriptionID string
	// Now is when the first attempt is due.
	Now time.Time
}

// QueueCharge puts a pending subscription in the charge queue, where the worker charges the customer's saved
// card. Asking again starts over: the attempts and the last error are cleared.
func (s *SubscriptionCase) QueueCharge(ctx context.Context, in QueueChargeInput) error {
	queued, err := s.gateway.Patch(ctx, g.PatchFilter{
		ID:     in.SubscriptionID,
		Status: subscription.StatusPendingPayment,
	}, g.PatchValues{
		NextChargeAt: &sql.Null[time.Time]{V: in.Now, Valid: true},
		// A new request starts over: no attempts and no error yet.
		ChargeAttempts:  new(uint8(0)),
		LastChargeError: &sql.Null[string]{},
	})
	if err != nil {
		return err
	}

	if !queued {
		return s.handleNotQueuedCharge(ctx, in)
	}

	return nil
}

func (s *SubscriptionCase) handleNotQueuedCharge(ctx context.Context, in QueueChargeInput) error {
	found, err := s.gateway.GetByID(ctx, g.GetByIDFilter{ID: in.SubscriptionID})
	if err != nil {
		return err
	}

	if found == nil {
		return errs.ErrSubscriptionNotFound
	}

	// Paid in the meantime (the webhook arrived first): the same answer as a request that found it paid.
	if found.Status == subscription.StatusActive {
		logger.GetWideEvent(ctx).MarkPaymentIdempotent()

		return nil
	}

	return fmt.Errorf("%w: status %s", errs.ErrSubscriptionNotPayable, found.Status)
}
