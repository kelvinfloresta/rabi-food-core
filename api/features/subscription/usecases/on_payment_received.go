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

const (
	unexpectedUnknownPayment = "unknown_payment"
	unexpectedOtherCharge    = "other_charge"
	unexpectedAmountMismatch = "amount_mismatch"
)

type OnPaymentReceivedInput struct {
	SubscriptionID  string
	PaymentIntentID string
	AmountCents     int64
	Provider        string
	PaidAt          time.Time
}

// OnPaymentReceived records a payment the provider confirmed and activates the subscription it paid for.
func (c *SubscriptionCase) OnPaymentReceived(ctx context.Context, in OnPaymentReceivedInput) error {
	wd := logger.GetWideEvent(ctx)
	wd.TrackSubscriptionPayment(in.SubscriptionID, in.PaymentIntentID, in.Provider, in.AmountCents)

	// No purchase costs nothing, and a zero amount would mean "any amount" to the filter below.
	if in.AmountCents <= 0 {
		reportUnexpected(ctx, unexpectedAmountMismatch)

		return nil
	}

	active := subscription.StatusActive
	confirmed, err := c.gateway.Patch(ctx, g.PatchFilter{
		ID:                       in.SubscriptionID,
		Status:                   subscription.StatusPendingPayment,
		Amount:                   uint(in.AmountCents),
		ExternalPaymentIDUnsetOr: in.PaymentIntentID,
	}, g.PatchValues{
		Status:            &active,
		ExternalPaymentID: &in.PaymentIntentID,
		PaidAt:            &in.PaidAt,
		// Paid: the charge queue has nothing left to do with it.
		NextChargeAt: &sql.Null[time.Time]{},
	})
	if err != nil {
		return err
	}
	if confirmed {
		return nil
	}

	return c.handleNotConfirmedPayment(ctx, in)
}

// handleNotConfirmedPayment finds out why the conditional update changed nothing.
func (c *SubscriptionCase) handleNotConfirmedPayment(ctx context.Context, in OnPaymentReceivedInput) error {
	found, err := c.gateway.GetByID(ctx, g.GetByIDFilter{ID: in.SubscriptionID})
	if err != nil {
		return err
	}

	if found == nil {
		reportUnexpected(ctx, unexpectedUnknownPayment)

		return nil
	}

	switch {
	case found.ExternalPaymentID != nil && *found.ExternalPaymentID != in.PaymentIntentID:
		reportUnexpected(ctx, unexpectedOtherCharge)
	case int64(found.Amount) != in.AmountCents: //nolint:gosec // prices in cents are far below the limit
		reportUnexpected(ctx, unexpectedAmountMismatch)
	case found.Status == subscription.StatusActive:
		logger.GetWideEvent(ctx).MarkPaymentIdempotent()
	default:
		return errs.ErrUnknownBusinessReason
	}

	return nil
}

// reportUnexpected records a charge that matches no subscription's payment. It answers success all the same, or the provider
// would send it again for days; the money stays at the provider until someone returns it there.
func reportUnexpected(ctx context.Context, reason string) {
	logger.GetWideEvent(ctx).TrackPaymentNonFatalError(fmt.Errorf("%w: %s", errs.ErrUnexpectedCharge, reason))
}
