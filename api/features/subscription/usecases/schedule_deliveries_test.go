//nolint:testpackage // scheduleDeliveries is not exported
package usecases

import (
	"fmt"
	"testing"
	"time"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// wednesday is 2026-03-04 at 23:30 in São Paulo, already Thursday in UTC.
var wednesday = time.Date(2026, 3, 5, 2, 30, 0, 0, time.UTC)

func newSchedule(schedules ...[]subscription.DeliveryDay) *deliverySchedule {
	schedule := &deliverySchedule{
		Timezone:  "America/Sao_Paulo",
		CreatedAt: wednesday.AddDate(0, -1, 0),
	}
	for index, days := range schedules {
		schedule.Items = append(schedule.Items, subscription.Item{
			ProductID: fmt.Sprintf("product%d", index), Status: subscription.ItemStatusActive, Quantity: 1,
			TotalCycles: 5, RemainingCycles: 5, DeliveryDays: days,
		})
	}

	return schedule
}

func on(weekday time.Weekday, startHour, endHour uint8) subscription.DeliveryDay {
	return subscription.DeliveryDay{Weekday: uint8(weekday), StartHour: startHour, EndHour: endHour}
}

func Test_ScheduleDeliveries(t *testing.T) {
	t.Run("the weekday is the tenant's, not the server's", func(t *testing.T) {
		schedule := newSchedule(
			[]subscription.DeliveryDay{on(time.Thursday, 0, 2)},
			[]subscription.DeliveryDay{on(time.Friday, 0, 2)},
		)

		deliveries, err := scheduleDeliveries(schedule, wednesday)

		require.NoError(t, err)
		require.Len(t, deliveries, 1)
		// Thursday at 0:00 in São Paulo.
		assert.True(t, deliveries[0].ScheduledDate.Equal(time.Date(2026, 3, 5, 3, 0, 0, 0, time.UTC)))
		assert.Equal(t, "product0", deliveries[0].Items[0].ProductID)
	})

	t.Run("products that start together share a delivery with the shortest window", func(t *testing.T) {
		schedule := newSchedule(
			[]subscription.DeliveryDay{on(time.Thursday, 10, 18)},
			[]subscription.DeliveryDay{on(time.Thursday, 15, 18)},
			[]subscription.DeliveryDay{on(time.Thursday, 10, 12)},
		)

		deliveries, err := scheduleDeliveries(schedule, wednesday)

		require.NoError(t, err)
		require.Len(t, deliveries, 2)
		assert.Len(t, deliveries[0].Items, 2)
		assert.EqualValues(t, 12, deliveries[0].EndHour)
		assert.Len(t, deliveries[1].Items, 1)
		assert.EqualValues(t, 15, deliveries[1].StartHour)
	})

	t.Run("running again with the deliveries created creates nothing and takes no other cycle", func(t *testing.T) {
		schedule := newSchedule([]subscription.DeliveryDay{on(time.Thursday, 10, 12)})
		deliveries, err := scheduleDeliveries(schedule, wednesday)
		require.NoError(t, err)
		schedule.Deliveries = deliveries

		for _, later := range []time.Duration{0, time.Hour, 8 * time.Hour, 11 * time.Hour} {
			again, err := scheduleDeliveries(schedule, wednesday.Add(later))
			require.NoError(t, err)
			assert.Empty(t, again)
		}

		assert.EqualValues(t, 4, schedule.Items[0].RemainingCycles)
	})

	t.Run("a cutoff longer than a day still creates the delivery before its cutoff", func(t *testing.T) {
		schedule := newSchedule([]subscription.DeliveryDay{on(time.Saturday, 10, 12)})
		schedule.CutoffOffsetMinutes = 48 * 60

		deliveries, err := scheduleDeliveries(schedule, wednesday)

		require.NoError(t, err)
		require.Len(t, deliveries, 1)
		assert.True(t, deliveries[0].CutoffAt.After(wednesday))
	})

	t.Run("a delivery whose cutoff has already passed is not created", func(t *testing.T) {
		schedule := newSchedule([]subscription.DeliveryDay{on(time.Thursday, 10, 12)})
		schedule.CutoffOffsetMinutes = 11 * 60

		deliveries, err := scheduleDeliveries(schedule, wednesday)

		require.NoError(t, err)
		assert.Empty(t, deliveries)
	})

	t.Run("the first delivery respects the tenant's lead time", func(t *testing.T) {
		schedule := newSchedule([]subscription.DeliveryDay{on(time.Thursday, 10, 12)})
		schedule.CreatedAt = wednesday
		schedule.OrderLeadMinutes = 11 * 60

		deliveries, err := scheduleDeliveries(schedule, wednesday)

		require.NoError(t, err)
		assert.Empty(t, deliveries)
	})

	t.Run("a product already delivered today is not delivered again when its hour changes", func(t *testing.T) {
		schedule := newSchedule([]subscription.DeliveryDay{on(time.Thursday, 10, 12)})
		deliveries, err := scheduleDeliveries(schedule, wednesday)
		require.NoError(t, err)
		schedule.Deliveries = deliveries
		schedule.Items[0].DeliveryDays = []subscription.DeliveryDay{on(time.Thursday, 18, 20)}
		noon := time.Date(2026, 3, 5, 15, 0, 0, 0, time.UTC)

		again, err := scheduleDeliveries(schedule, noon)

		require.NoError(t, err)
		assert.Empty(t, again)
		assert.EqualValues(t, 4, schedule.Items[0].RemainingCycles)
	})

	t.Run("should schedule only one delivery when only one cycle is left, even when two days are due in the same run", func(t *testing.T) {
		// Thursday at 20:00 and Friday at 0:00 in São Paulo both have their cutoff within the next 24 hours.
		days := []subscription.DeliveryDay{on(time.Thursday, 20, 22), on(time.Friday, 0, 2)}
		withCycles := newSchedule(days)
		withCycles.CutoffOffsetMinutes = 60
		both, err := scheduleDeliveries(withCycles, wednesday)
		require.NoError(t, err)
		require.Len(t, both, 2, "both days are due in this run")

		schedule := newSchedule(days)
		schedule.CutoffOffsetMinutes = 60
		schedule.Items[0].RemainingCycles = 1

		deliveries, err := scheduleDeliveries(schedule, wednesday)

		require.NoError(t, err)
		require.Len(t, deliveries, 1)
		// Thursday at 20:00 in São Paulo: the earliest day takes the cycle.
		assert.True(t, deliveries[0].ScheduledDate.Equal(time.Date(2026, 3, 5, 23, 0, 0, 0, time.UTC)))
		assert.EqualValues(t, 0, schedule.Items[0].RemainingCycles)
	})

	t.Run("finished products are not delivered", func(t *testing.T) {
		schedule := newSchedule([]subscription.DeliveryDay{on(time.Thursday, 10, 12)})
		schedule.Items[0].RemainingCycles = 0

		deliveries, err := scheduleDeliveries(schedule, wednesday)

		require.NoError(t, err)
		assert.Empty(t, deliveries)
	})

	t.Run("an unknown timezone is an error, never a delivery at the wrong hour", func(t *testing.T) {
		schedule := newSchedule([]subscription.DeliveryDay{on(time.Thursday, 10, 12)})
		schedule.Timezone = "Mars/Olympus"

		_, err := scheduleDeliveries(schedule, wednesday)

		require.ErrorIs(t, err, errs.ErrTenantTimezoneInvalid)
	})
}
