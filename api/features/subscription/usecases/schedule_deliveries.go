package usecases

import (
	"fmt"
	"slices"
	"time"
	_ "time/tzdata" // the production image has no timezone database

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
)

// deliveryHorizon is how long before its cutoff a delivery is created. The job runs several times within it,
// so a failed run delays no delivery.
const deliveryHorizon = 24 * time.Hour

// recentDeliveries covers the whole current day in any timezone: what was already delivered today decides
// whether a product can still be delivered today.
const recentDeliveries = 48 * time.Hour

// deliverySchedule is what deciding a subscription's next deliveries needs.
type deliverySchedule struct {
	// Items lose one cycle for each delivery that carries them.
	Items []subscription.Item
	// Deliveries are the ones already created, recent and future: they are never created again.
	Deliveries          []subscription.Delivery
	Timezone            string
	CutoffOffsetMinutes uint16
	OrderLeadMinutes    uint16
	CreatedAt           time.Time
}

// scheduleDeliveries returns the deliveries due by now that were not created yet, taking one cycle of each item
// they carry from schedule.Items. Running it again with the deliveries it returned creates nothing.
func scheduleDeliveries(schedule *deliverySchedule, now time.Time) ([]subscription.Delivery, error) {
	location, err := time.LoadLocation(schedule.Timezone)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrTenantTimezoneInvalid, err)
	}

	deliveries := make([]subscription.Delivery, 0)

	for _, slot := range findSlots(schedule, now, location) {
		item := &schedule.Items[slot.item]
		if item.RemainingCycles == 0 {
			continue
		}
		item.RemainingCycles--

		carried := subscription.DeliveryItem{
			ProductID:   item.ProductID,
			ProductName: item.ProductName,
			Quantity:    item.Quantity,
		}

		last := len(deliveries) - 1
		if last >= 0 && deliveries[last].ScheduledDate.Equal(slot.at) {
			deliveries[last].Items = append(deliveries[last].Items, carried)
			deliveries[last].EndHour = min(deliveries[last].EndHour, slot.day.EndHour)

			continue
		}

		deliveries = append(deliveries, subscription.Delivery{
			ScheduledDate: slot.at,
			StartHour:     slot.day.StartHour,
			EndHour:       slot.day.EndHour,
			CutoffAt:      slot.cutoffAt,
			Items:         []subscription.DeliveryItem{carried},
			Status:        subscription.DeliveryStatusScheduled,
		})
	}

	return deliveries, nil
}

type deliverySlot struct {
	at       time.Time
	cutoffAt time.Time
	day      subscription.DeliveryDay
	// item is the index of the item in the schedule.
	item int
}

// findSlots lists when each active item is due, in order, leaving out what the deliveries already created take.
func findSlots(schedule *deliverySchedule, now time.Time, location *time.Location) []deliverySlot {
	cutoffOffset := time.Duration(schedule.CutoffOffsetMinutes) * time.Minute
	earliest := schedule.CreatedAt.Add(time.Duration(schedule.OrderLeadMinutes) * time.Minute)
	slots := make([]deliverySlot, 0)

	for _, date := range datesUntil(now, now.Add(deliveryHorizon+cutoffOffset), location) {
		for index, item := range schedule.Items {
			if item.Status != subscription.ItemStatusActive {
				continue
			}

			for _, day := range item.DeliveryDays {
				if time.Weekday(day.Weekday) != date.Weekday() {
					continue
				}

				at := time.Date(date.Year(), date.Month(), date.Day(), int(day.StartHour), 0, 0, 0, location).UTC()
				cutoffAt := at.Add(-cutoffOffset)
				isDue := cutoffAt.After(now) && !cutoffAt.After(now.Add(deliveryHorizon)) && !at.Before(earliest)
				if !isDue || isTaken(schedule.Deliveries, item.ProductID, at, location) {
					continue
				}

				slots = append(slots, deliverySlot{at: at, cutoffAt: cutoffAt, day: day, item: index})
			}
		}
	}

	slices.SortStableFunc(slots, func(a, b deliverySlot) int { return a.at.Compare(b.at) })

	return slots
}

// isTaken reports whether a delivery already created occupies the hour or takes the item on that day: a
// product is delivered at most once a day, also when its hour changes after that day's delivery was created.
func isTaken(created []subscription.Delivery, productID string, at time.Time, location *time.Location) bool {
	return slices.ContainsFunc(created, func(delivery subscription.Delivery) bool {
		if delivery.ScheduledDate.Equal(at) {
			return true
		}
		if delivery.ScheduledDate.In(location).Format(time.DateOnly) != at.In(location).Format(time.DateOnly) {
			return false
		}

		return slices.ContainsFunc(delivery.Items, func(carried subscription.DeliveryItem) bool {
			return carried.ProductID == productID
		})
	})
}

// datesUntil lists the calendar days, in the location, from one instant to another, both included.
func datesUntil(from, to time.Time, location *time.Location) []time.Time {
	start := from.In(location)
	dates := make([]time.Time, 0)

	for offset := 0; ; offset++ {
		date := time.Date(start.Year(), start.Month(), start.Day()+offset, 0, 0, 0, 0, location)
		if date.After(to) {
			return dates
		}
		dates = append(dates, date)
	}
}
