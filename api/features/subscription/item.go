package subscription

import (
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"
)

// ItemStatus is the lifecycle of one product of a subscription.
type ItemStatus string

const ItemStatusActive ItemStatus = "active"

const (
	lastWeekday = 6
	lastHour    = 23
)

type DeliveryDay struct {
	Weekday   uint8 `json:"weekday"   validate:"min=0,max=6"`  // 0 = Sunday … 6 = Saturday
	StartHour uint8 `json:"startHour" validate:"min=0,max=23"` // 0–23
	EndHour   uint8 `json:"endHour"   validate:"min=1,max=23"` // 0–23
}

// Item is one product of a subscription, as stored in subscriptions.items. Prices and discounts are per
// delivery, so the value of any number of deliveries is exact in cents.
type Item struct {
	// ProductID identifies the item: a subscription has each product only once.
	ProductID        string        `json:"productId"`
	ProductName      string        `json:"productName"`
	Quantity         uint          `json:"quantity"`
	UnitPrice        uint          `json:"unitPrice"`
	QuantityDiscount uint          `json:"quantityDiscount"`
	CycleDiscount    uint          `json:"cycleDiscount"`
	TotalCycles      uint          `json:"totalCycles"`
	RemainingCycles  uint          `json:"remainingCycles"`
	DeliveryDays     []DeliveryDay `json:"deliveryDays"`
	Status           ItemStatus    `json:"status"`
	AutoRenew        bool          `json:"autoRenew"`
}

func (i Item) validate() error {
	invalid := func(reason string) error {
		return fmt.Errorf("%w: item %q: %s", errs.ErrSubscriptionItemsInvalid, i.ProductID, reason)
	}

	switch {
	case i.ProductID == "" || i.ProductName == "":
		return invalid("missing identification")
	case i.Status != ItemStatusActive:
		return invalid("unknown status")
	case i.Quantity == 0:
		return invalid("no quantity")
	case i.QuantityDiscount+i.CycleDiscount > i.UnitPrice*i.Quantity:
		return invalid("discounts above the price")
	case i.RemainingCycles > i.TotalCycles:
		return invalid("more remaining cycles than were sold")
	}

	err := ValidateDeliveryDays(i.DeliveryDays)
	if err != nil {
		return fmt.Errorf("%w: item %q: %w", errs.ErrSubscriptionItemsInvalid, i.ProductID, err)
	}

	return nil
}

// ValidateDeliveryDays checks a weekly schedule: at least one day, and each weekday only once.
func ValidateDeliveryDays(days []DeliveryDay) error {
	if len(days) == 0 {
		return errs.ErrInvalidDeliveryDays
	}

	seen := make(map[uint8]struct{}, len(days))
	for _, day := range days {
		if day.Weekday > lastWeekday || day.StartHour > lastHour || day.EndHour > lastHour {
			return errs.ErrInvalidDeliveryDays
		}
		if _, exists := seen[day.Weekday]; exists {
			return errs.DuplicateDeliveryWeekday(day.Weekday)
		}
		seen[day.Weekday] = struct{}{}
	}

	return nil
}

// ValidateItems checks what the database cannot: items is a JSONB column. Use cases run it before every write.
func ValidateItems(items []Item) error {
	if len(items) == 0 {
		return fmt.Errorf("%w: no items", errs.ErrSubscriptionItemsInvalid)
	}

	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if _, exists := seen[item.ProductID]; exists {
			return fmt.Errorf("%w: duplicate product %q", errs.ErrSubscriptionItemsInvalid, item.ProductID)
		}
		seen[item.ProductID] = struct{}{}

		err := item.validate()
		if err != nil {
			return err
		}
	}

	return nil
}

// WeekdaysMask has one bit per weekday on which an active item delivers (bit 0 = Sunday … bit 6 = Saturday).
func WeekdaysMask(items []Item) uint8 {
	mask := uint8(0)
	for _, item := range items {
		if item.Status != ItemStatusActive {
			continue
		}
		for _, day := range item.DeliveryDays {
			mask |= 1 << day.Weekday
		}
	}

	return mask
}
