package subscription

import "time"

// PaymentStatus is the lifecycle of a payment.
type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusPaid    PaymentStatus = "paid"
)

func (s PaymentStatus) String() string {
	return string(s)
}

type PaymentKind string

const PaymentPurchase PaymentKind = "purchase"

// Payment is one charge of a subscription.
type Payment struct {
	ID                string
	Kind              PaymentKind
	CheckoutKey       string
	ExternalPaymentID string
	Amount            uint
	Status            PaymentStatus
	PaidAt            *time.Time
	CreatedAt         time.Time
}

func IsOpenPayment(status PaymentStatus) bool {
	return status == PaymentStatusPending
}

// IsOpen reports whether the customer can still pay it.
func (p *Payment) IsOpen() bool {
	return IsOpenPayment(p.Status)
}
