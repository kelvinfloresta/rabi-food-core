package cron

import (
	"context"
	"time"

	payment_usecases "github.com/Rabi-IT/rabi-food-core/features/payment/usecases"
	"github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
	"github.com/samber/do"
)

func Start(ctx context.Context, injector *do.Injector) {
	// No job depends on the hour it runs at: what is due is decided in each tenant's timezone.
	scheduler := newCron(time.UTC)

	subscriptionCase := do.MustInvoke[*usecases.SubscriptionCase](injector)
	paymentCase := do.MustInvoke[*payment_usecases.PaymentCase](injector)

	jobs := []Job{
		{
			Schedule: "0 * * * *",
			Name:     "create-deliveries",
			Run: func(ctx context.Context) error {
				return subscriptionCase.CreateDeliveries(ctx, time.Now().UTC())
			},
		},
		{
			// One batch a minute; a charge waits at most that long after it is queued.
			Schedule: "* * * * *",
			Name:     "charge-queued",
			Run: func(ctx context.Context) error {
				return paymentCase.ChargeQueued(ctx, time.Now().UTC())
			},
		},
	}

	for _, job := range jobs {
		err := scheduler.register(ctx, job)
		if err != nil {
			logger.Get(ctx).Fatal().Err(err).Str("job", job.Name).Msg("Failed to register cron job")
		}
	}

	scheduler.start(ctx)
}
