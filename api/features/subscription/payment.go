package subscription

// PaymentStatus is the lifecycle of a payment.
type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusPaid    PaymentStatus = "paid"
)

func (s PaymentStatus) String() string {
	return string(s)
}

// IsOpen reports whether the customer can still pay a payment in this status.
func (s PaymentStatus) IsOpen() bool {
	return s == PaymentStatusPending
}

type PaymentKind string

const PaymentPurchase PaymentKind = "purchase"
