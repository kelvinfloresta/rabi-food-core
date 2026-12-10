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
	location := time.UTC
	scheduler := newCron(location)

	subscriptionCase := do.MustInvoke[*usecases.SubscriptionCase](injector)
	paymentCase := do.MustInvoke[*payment_usecases.PaymentCase](injector)

	err := scheduler.register(ctx, Job{
		Schedule: "0 0 * * *",
		Name:     "create-deliveries",
		Run: func(ctx context.Context) error {
			tomorrow := time.Now().In(location).AddDate(0, 0, 1)

			return subscriptionCase.CreateDeliveriesByDate(ctx, usecases.CreateDeliveriesByDateInput{
				Date: tomorrow,
			})
		},
	})

	if err != nil {
		logger.Get(ctx).Fatal().Err(err).Msg("Failed to create delivery scheduler")
	}

	err = scheduler.register(ctx, Job{
		// One batch a minute; a charge waits at most that long after it is queued.
		Schedule: "* * * * *",
		Name:     "charge-queued",
		Run: func(ctx context.Context) error {
			return paymentCase.ChargeQueued(ctx, time.Now().UTC())
		},
	})
	if err != nil {
		logger.Get(ctx).Fatal().Err(err).Msg("Failed to create charge queue worker")
	}

	scheduler.start(ctx)
}
