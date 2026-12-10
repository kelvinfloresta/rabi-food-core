package usecases

import (
	"context"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/database/filter"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
)

type AttachExternalPaymentInput struct {
	SubscriptionID    string
	ExternalPaymentID string
}

// AttachExternalPayment records the provider's charge of a subscription before any card is tried on it, so the
// charge can always be found again.
func (c *SubscriptionCase) AttachExternalPayment(ctx context.Context, in AttachExternalPaymentInput) error {
	attached, err := c.gateway.Patch(ctx, g.PatchFilter{
		ID:     in.SubscriptionID,
		Status: subscription.StatusPendingPayment,
		// Never replaces a recorded charge: once the provider forgets the idempotency key (after 24 hours),
		// creating the charge again returns a new one, and the first would be left unknown to us.
		HasExternalPaymentID: filter.False,
	}, g.PatchValues{
		ExternalPaymentID: &in.ExternalPaymentID,
	})
	if err != nil {
		return err
	}

	if attached {
		return nil
	}

	return c.handleNotAttachedPayment(ctx, in)
}

// handleNotAttachedPayment finds out why the conditional update changed nothing.
func (c *SubscriptionCase) handleNotAttachedPayment(ctx context.Context, in AttachExternalPaymentInput) error {
	found, err := c.gateway.GetByID(ctx, g.GetByIDFilter{ID: in.SubscriptionID})
	if err != nil {
		return err
	}

	if found == nil {
		return errs.ErrSubscriptionNotFound
	}

	// Two attempts at once created the same charge (its idempotency key is the subscription), and the other one
	// recorded it first.
	if found.ExternalPaymentID != nil && *found.ExternalPaymentID == in.ExternalPaymentID {
		logger.GetWideEvent(ctx).MarkPaymentIdempotent()

		return nil
	}

	if found.Status != subscription.StatusPendingPayment {
		return errs.ErrPaymentAlreadyProcessed
	}

	if found.ExternalPaymentID != nil {
		logger.GetWideEvent(ctx).TrackPaymentConflict(*found.ExternalPaymentID)

		return errs.ErrPaymentExternalIDConflict
	}

	return errs.ErrUnknownBusinessReason
}
