package subscription

// Status is the lifecycle of the purchase as a whole.
type Status string

const (
	// StatusPendingPayment has no delivery until its payment is confirmed.
	StatusPendingPayment Status = "pending_payment"
	StatusActive         Status = "active"
)

func (s Status) String() string {
	return string(s)
}
