package usecases

import (
	"context"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
)

// RecordChargeResults writes how a batch of claimed charges went, in one statement. A subscription paid in the
// meantime (by the webhook) keeps its state: only one still waiting for payment changes.
func (s *SubscriptionCase) RecordChargeResults(ctx context.Context, results []g.RecordChargeResultsInput) error {
	return s.gateway.RecordChargeResults(ctx, g.RecordChargeResultsFilter{
		Status: subscription.StatusPendingPayment,
	}, results)
}
