//nolint:tagliatelle // the JSON tags are the fields of JSONB columns
package subscription

import "time"

// DeliveryStatus is the lifecycle of a delivery.
type DeliveryStatus string

const (
	DeliveryStatusScheduled DeliveryStatus = "scheduled"
	DeliveryStatusSkipped   DeliveryStatus = "skipped"
	DeliveryStatusLocked    DeliveryStatus = "locked"
	DeliveryStatusDelivered DeliveryStatus = "delivered"
	DeliveryStatusFailed    DeliveryStatus = "failed_delivery"
)

// DeliveryItem is one product carried by a delivery, copied from the subscription.
type DeliveryItem struct {
	ItemID      string `json:"item_id"`
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    uint   `json:"quantity"`
}

// Delivery is the items that start at the same hour on the same day.
type Delivery struct {
	ID            string
	ScheduledDate time.Time
	StartHour     uint8
	EndHour       uint8
	CutoffAt      time.Time
	Items         []DeliveryItem
	Status        DeliveryStatus
}

// IsLocked reports whether the deadline for changes has passed.
func (d Delivery) IsLocked(now time.Time) bool {
	return !d.CutoffAt.After(now) || d.Status != DeliveryStatusScheduled
}
