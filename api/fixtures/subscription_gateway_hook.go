package fixtures

import (
	"context"
	"sync"
	"testing"

	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
)

// hookedSubscriptionGateway is the real subscription gateway with a hook a test sets to act right before the
// deliveries job writes: what another process could do between the job's read and its write, with no delay and
// no race. Every other method is the real one.
type hookedSubscriptionGateway struct {
	g.SubscriptionGateway

	mu                     sync.Mutex
	beforeCreateDeliveries func()
}

func (h *hookedSubscriptionGateway) CreateDeliveries(
	ctx context.Context, filter g.CreateDeliveriesFilter, input g.CreateDeliveriesInput,
) (bool, error) {
	h.mu.Lock()
	hook := h.beforeCreateDeliveries
	// Once: the hook may run the job again, which writes through here too.
	h.beforeCreateDeliveries = nil
	h.mu.Unlock()

	if hook != nil {
		hook()
	}

	return h.SubscriptionGateway.CreateDeliveries(ctx, filter, input)
}

// BeforeDeliveriesAreWritten runs act once, the next time the deliveries job is about to write a subscription it
// already read. The test fails if the job never gets there, so a hook that did not run cannot pass unnoticed.
func (subscriptionFixture) BeforeDeliveriesAreWritten(t *testing.T, act func()) {
	t.Helper()

	testSubscriptionGateway.mu.Lock()
	testSubscriptionGateway.beforeCreateDeliveries = act
	testSubscriptionGateway.mu.Unlock()

	t.Cleanup(func() {
		testSubscriptionGateway.mu.Lock()
		defer testSubscriptionGateway.mu.Unlock()

		if testSubscriptionGateway.beforeCreateDeliveries != nil {
			testSubscriptionGateway.beforeCreateDeliveries = nil
			t.Error("the deliveries job never reached its write, so the hook did not run")
		}
	})
}
