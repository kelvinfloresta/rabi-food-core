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
	// ProductID points to the subscription item: a subscription has each product only once.
	ProductID   string `json:"productId"`
	ProductName string `json:"productName"`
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
