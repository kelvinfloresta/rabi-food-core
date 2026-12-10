package usecases

import (
	"context"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
)

// ClaimCharges takes one batch of the due charges of the queue; see the gateway for how a claim works. Only
// subscriptions waiting for payment are charged.
func (s *SubscriptionCase) ClaimCharges(
	ctx context.Context, filter g.ClaimChargesFilter,
) ([]g.ClaimChargesOutput, error) {
	filter.Status = subscription.StatusPendingPayment

	return s.gateway.ClaimCharges(ctx, filter)
}
