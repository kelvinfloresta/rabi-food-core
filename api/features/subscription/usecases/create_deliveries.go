package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
)

// CreateDeliveries creates the deliveries that are due in each tenant's timezone. It reads every candidate and
// its deliveries in two queries, and writes each subscription on its own, without locks: one that changed since
// it was read is left to the next run, and one that fails does not hold back the others. Running it again
// creates nothing twice.
func (s *SubscriptionCase) CreateDeliveries(ctx context.Context, now time.Time) error {
	candidates, err := s.gateway.List(ctx, g.ListFilter{
		Status:          subscription.StatusActive,
		HasDeliveryDays: true,
	})
	if err != nil {
		return err
	}

	failures := jobFailures{}
	due := make([]g.ListOutput, 0, len(candidates))
	for _, candidate := range candidates {
		mayDeliver, err := hasDeliveryDay(candidate, now)
		if err != nil {
			failures.add(candidate.ID, err)

			continue
		}
		if mayDeliver {
			due = append(due, candidate)
		}
	}

	created, err := s.deliveriesByID(ctx, due, now)
	if err != nil {
		return err
	}

	count := 0
	for _, candidate := range due {
		deliveries, err := s.createDeliveriesOf(ctx, candidate, created[candidate.ID], now)
		if err != nil {
			failures.add(candidate.ID, err)

			continue
		}
		count += deliveries
	}

	logger.GetWideEvent(ctx).TrackDeliveryScheduling(len(candidates), count)

	return failures.err(len(candidates))
}

// deliveriesByID reads the recent and future deliveries of every candidate in one query.
func (s *SubscriptionCase) deliveriesByID(
	ctx context.Context, candidates []g.ListOutput, now time.Time,
) (map[string][]subscription.Delivery, error) {
	if len(candidates) == 0 {
		return nil, nil
	}

	ids := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		ids = append(ids, candidate.ID)
	}

	found, err := s.gateway.ListDeliveries(ctx, g.ListDeliveriesFilter{
		SubscriptionIDs: ids,
		ScheduledAfter:  now.Add(-recentDeliveries),
	})
	if err != nil {
		return nil, err
	}

	deliveries := make(map[string][]subscription.Delivery, len(candidates))
	for _, delivery := range found {
		deliveries[delivery.SubscriptionID] = append(deliveries[delivery.SubscriptionID], subscription.Delivery{
			ID:            delivery.ID,
			ScheduledDate: delivery.ScheduledDate,
			StartHour:     delivery.StartHour,
			EndHour:       delivery.EndHour,
			CutoffAt:      delivery.CutoffAt,
			Items:         delivery.Items,
			Status:        delivery.Status,
		})
	}

	return deliveries, nil
}

// createDeliveriesOf writes the subscription's due deliveries and the cycles they take, and returns how many it
// created: none when it changed since it was read.
func (s *SubscriptionCase) createDeliveriesOf(
	ctx context.Context, candidate g.ListOutput, created []subscription.Delivery, now time.Time,
) (int, error) {
	schedule := &deliverySchedule{
		Items:               candidate.Items,
		Deliveries:          created,
		Timezone:            candidate.Timezone,
		CutoffOffsetMinutes: candidate.CutoffOffsetMinutes,
		OrderLeadMinutes:    candidate.OrderLeadMinutes,
		CreatedAt:           candidate.CreatedAt,
	}

	deliveries, err := scheduleDeliveries(schedule, now)
	if err != nil || len(deliveries) == 0 {
		return 0, err
	}

	err = subscription.ValidateItems(schedule.Items)
	if err != nil {
		return 0, err
	}

	written, err := s.gateway.CreateDeliveries(ctx, g.CreateDeliveriesFilter{
		ID:        candidate.ID,
		Status:    subscription.StatusActive,
		UpdatedAt: candidate.UpdatedAt,
	}, g.CreateDeliveriesInput{
		Items:               schedule.Items,
		Deliveries:          deliveries,
		MaxAttemptsPerOrder: candidate.MaxAttemptsPerOrder,
	})
	if err != nil || !written {
		return 0, err
	}

	return len(deliveries), nil
}

func hasDeliveryDay(candidate g.ListOutput, now time.Time) (bool, error) {
	location, err := time.LoadLocation(candidate.Timezone)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errs.ErrTenantTimezoneInvalid, err)
	}

	until := now.Add(deliveryHorizon + time.Duration(candidate.CutoffOffsetMinutes)*time.Minute)
	for _, date := range datesUntil(now, until, location) {
		if candidate.WeekdaysMask&(1<<uint8(date.Weekday())) != 0 {
			return true, nil
		}
	}

	return false, nil
}

// maxListedFailures keeps the log line of a job readable when everything fails.
const maxListedFailures = 20

// jobFailures lets a job go on after a failure and still fail in the end: one log line, with the first cause
// and which others failed, so one that always fails does not hide them.
type jobFailures struct {
	count  int
	listed []string
	first  error
}

func (f *jobFailures) add(id string, err error) {
	f.count++
	if f.first == nil {
		f.first = err
	}
	if len(f.listed) < maxListedFailures {
		f.listed = append(f.listed, id+"="+errs.CodeOf(err))
	}
}

func (f *jobFailures) err(total int) error {
	if f.first == nil {
		return nil
	}

	return fmt.Errorf("%d of %d failed (%s), first: %w", f.count, total, strings.Join(f.listed, ", "), f.first)
}
