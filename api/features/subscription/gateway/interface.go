package subscription_gateway

import (
	"context"
	"time"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	"github.com/Rabi-IT/rabi-food-core/libs/database"
	"github.com/Rabi-IT/rabi-food-core/libs/database/filter"
)

type SubscriptionGateway interface {
	// Create writes the subscription and its first payment together. It returns false, writing nothing, when
	// the checkout key was already used.
	Create(ctx context.Context, input CreateInput) (bool, error)
	GetByID(ctx context.Context, filter GetByIDFilter) (*GetByIDOutput, error)
	ListPayments(ctx context.Context, filter ListPaymentsFilter) ([]ListPaymentsOutput, error)
	GetPaymentByID(ctx context.Context, filter GetPaymentByIDFilter) (*GetPaymentByIDOutput, error)
	GetPaymentByCheckoutKey(
		ctx context.Context, filter GetPaymentByCheckoutKeyFilter,
	) (*GetPaymentByCheckoutKeyOutput, error)
	// PatchPayment returns false, changing nothing, when no payment matches the filter.
	PatchPayment(ctx context.Context, filter PatchPaymentFilter, values PatchPaymentValues) (bool, error)
	// ConfirmPayment marks a pending payment paid and activates its subscription, together. It returns nil,
	// changing nothing, when no pending payment matches the ID, the amount and the charge.
	ConfirmPayment(ctx context.Context, input ConfirmPaymentInput) (*ConfirmPaymentOutput, error)
	// Change is the only way to alter a subscription, its payments or its deliveries. It locks the
	// subscription, lets change edit the state, and writes the result in the same transaction; an error from
	// change writes nothing. change must not call other services: it runs with the row locked.
	Change(ctx context.Context, filter ChangeFilter, change func(state *State) error) error
	Paginate(ctx context.Context, filter PaginateFilter, paginate database.PaginateInput) (PaginateOutput, error)
	ListSchedulable(ctx context.Context) ([]SchedulableOutput, error)
	UpsertConfig(ctx context.Context, tenantID string, input UpsertConfigInput) error
	GetConfig(ctx context.Context, tenantID string) (*GetConfigOutput, error)
}

type CreateInput struct {
	ID                  string
	UserID              string
	TenantID            string
	Status              subscription.Status
	Items               []subscription.Item
	Notes               string
	CutoffOffsetMinutes uint16
	MaxAttemptsPerOrder uint8
	// The purchase's payment, written with the subscription.
	PaymentID          string
	PaymentCheckoutKey string
	PaymentAmount      uint
}

type GetByIDFilter struct {
	ID       string
	TenantID string
	UserID   string
}

// GetPaymentByIDFilter requires the ID. TenantID and UserID are optional: the caller fills them from the session
// to scope the payment to whoever is asking.
type GetPaymentByIDFilter struct {
	ID       string
	TenantID string
	UserID   string
}

type GetPaymentByIDOutput struct {
	ID                string                     `db:"id"`
	SubscriptionID    string                     `db:"subscription_id"`
	ExternalPaymentID *string                    `db:"external_payment_id"`
	Amount            uint                       `db:"amount"`
	Status            subscription.PaymentStatus `db:"status"`
}

type GetPaymentByCheckoutKeyFilter struct {
	CheckoutKey string
}

// GetPaymentByCheckoutKeyOutput carries the owner, so a key sent by someone else is refused.
type GetPaymentByCheckoutKeyOutput struct {
	ID             string `db:"id"`
	SubscriptionID string `db:"subscription_id"`
	TenantID       string `db:"tenant_id"`
	UserID         string `db:"user_id"`
}

type ConfirmPaymentInput struct {
	PaymentID         string
	ExternalPaymentID string
	// Amount must be the payment's: a charge of another amount pays nothing.
	Amount uint
	PaidAt time.Time
}

type ConfirmPaymentOutput struct {
	SubscriptionID string
}

type PatchPaymentFilter struct {
	ID     string
	Status subscription.PaymentStatus
	// HasExternalPaymentID set to False matches only payments not tried at the provider yet.
	HasExternalPaymentID filter.Bool
}

type PatchPaymentValues struct {
	ExternalPaymentID *string
}

type GetByIDOutput struct {
	ID                  string              `db:"id"                    json:"id"`
	TenantID            string              `db:"tenant_id"             json:"tenantId"`
	UserID              string              `db:"user_id"               json:"userId"`
	Status              subscription.Status `db:"status"                json:"status"`
	Items               []subscription.Item `db:"items"                 json:"items"`
	Notes               string              `db:"notes"                 json:"notes"`
	CutoffOffsetMinutes uint16              `db:"cutoff_offset_minutes" json:"cutoffOffsetMinutes"`
	AutoRenew           bool                `db:"auto_renew"            json:"autoRenew"`
	CreatedAt           time.Time           `db:"created_at"            json:"createdAt"`
}

type ListPaymentsFilter struct {
	SubscriptionID string
	TenantID       string
	UserID         string
}

// ListPaymentsOutput is what the customer sees of a payment: never its provider's charge.
type ListPaymentsOutput struct {
	ID        string                     `db:"id"         json:"id"`
	Kind      subscription.PaymentKind   `db:"kind"       json:"kind"`
	Amount    uint                       `db:"amount"     json:"amount"`
	Status    subscription.PaymentStatus `db:"status"     json:"status"`
	PaidAt    *time.Time                 `db:"paid_at"    json:"paidAt,omitempty"`
	CreatedAt time.Time                  `db:"created_at" json:"createdAt"`
}

type ChangeFilter struct {
	ID       string
	TenantID string
	UserID   string
	// Now is the instant of the change. Only the deliveries around it and after it are loaded.
	Now time.Time
}

// State is a locked subscription. Edit Status, AutoRenew, Items, Payments and Deliveries in place; the other
// fields are read-only.
type State struct {
	ID        string
	TenantID  string
	UserID    string
	Status    subscription.Status
	AutoRenew bool
	Items     []subscription.Item
	// Payments goes from the oldest to the most recent.
	Payments []*ChangePayment
	// Deliveries are the recent and the future ones, in order.
	Deliveries []subscription.Delivery

	Timezone            string
	CutoffOffsetMinutes uint16
	OrderLeadMinutes    uint16
	CreatedAt           time.Time

	maxAttempts uint8
}

// Item returns the item to be edited in place, or nil.
func (s *State) Item(id string) *subscription.Item {
	for index := range s.Items {
		if s.Items[index].ID == id {
			return &s.Items[index]
		}
	}

	return nil
}

// ChangePayment is a payment of a locked subscription. Edit Status, PaidAt and ExternalPaymentID in place.
type ChangePayment struct {
	ID                string                     `db:"id"`
	ExternalPaymentID *string                    `db:"external_payment_id"`
	Amount            uint                       `db:"amount"`
	Status            subscription.PaymentStatus `db:"status"`
	PaidAt            *time.Time                 `db:"paid_at"`
}

// Payment returns the payment to be edited in place, or nil.
func (s *State) Payment(id string) *ChangePayment {
	for _, payment := range s.Payments {
		if payment.ID == id {
			return payment
		}
	}

	return nil
}

type PaginateFilter struct {
	UserID   string
	TenantID string
	Status   subscription.Status
}

type PaginateData struct {
	ID        string              `db:"id"         json:"id"`
	TenantID  string              `db:"tenant_id"  json:"tenantId"`
	UserID    string              `db:"user_id"    json:"userId"`
	Status    subscription.Status `db:"status"     json:"status"`
	Items     []subscription.Item `db:"items"      json:"items"`
	AutoRenew bool                `db:"auto_renew" json:"autoRenew"`
	CreatedAt time.Time           `db:"created_at" json:"createdAt"`
}

type PaginateOutput struct {
	Data     []PaginateData `json:"data"`
	MaxPages int            `json:"maxPages"`
}

// SchedulableOutput is what the delivery job needs to know whether a subscription may have deliveries to
// create, without opening its items.
type SchedulableOutput struct {
	ID                  string `db:"id"`
	WeekdaysMask        uint8  `db:"delivery_weekdays_mask"`
	CutoffOffsetMinutes uint16 `db:"cutoff_offset_minutes"`
	Timezone            string `db:"timezone"`
}

type DiscountRule struct {
	CyclesThreshold uint  `json:"cyclesThreshold" validate:"min=1"`
	Discount        uint8 `json:"discount"        validate:"min=1,max=100"` // percentage (1–100)
}

type UpsertConfigInput struct {
	TenantID            string `json:"-"`
	MaxAttemptsPerOrder uint8
	DiscountRules       []DiscountRule `validate:"dive"`
	CutoffOffsetMinutes uint16
	OrderLeadMinutes    uint16
	IsOpen              bool
}

type GetConfigOutput struct {
	MaxAttemptsPerOrder uint8          `db:"max_attempts_per_order" json:"maxAttemptsPerOrder"`
	DiscountRules       []DiscountRule `db:"discount_rules"         json:"discountRules"`
	CutoffOffsetMinutes uint16         `db:"cutoff_offset_minutes"  json:"cutoffOffsetMinutes"`
	OrderLeadMinutes    uint16         `db:"order_lead_minutes"     json:"orderLeadMinutes"`
	IsOpen              bool           `db:"is_open"                json:"isOpen"`
}
