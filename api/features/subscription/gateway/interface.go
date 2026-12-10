package subscription_gateway

import (
	"context"
	"errors"
	"time"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	"github.com/Rabi-IT/rabi-food-core/libs/database"
	"github.com/Rabi-IT/rabi-food-core/libs/database/filter"
)

type SubscriptionGateway interface {
	// Create writes the subscription with its payment. It returns ErrCheckoutKeyUsed, writing nothing, when the
	// checkout key was already used.
	Create(ctx context.Context, input CreateInput) error
	GetByCheckoutKey(ctx context.Context, filter GetByCheckoutKeyFilter) (*GetByCheckoutKeyOutput, error)
	GetByID(ctx context.Context, filter GetByIDFilter) (*GetByIDOutput, error)
	// Patch returns false, changing nothing, when no subscription matches the filter.
	Patch(ctx context.Context, filter PatchFilter, values PatchValues) (bool, error)
	// Change is the only way to alter a subscription's items or its deliveries. It locks the subscription, lets
	// change edit the state, and writes the result in the same transaction; an error from change writes
	// nothing. change must not call other services: it runs with the row locked.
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
	CheckoutKey         string
	Amount              uint
}

type GetByIDFilter struct {
	ID       string
	TenantID string
	UserID   string
}

// ErrCheckoutKeyUsed is a purchase whose checkout key another subscription already holds: a retry, a double click
// that arrived second, or someone else's key. The use case finds out which.
var ErrCheckoutKeyUsed = errors.New("checkout key already used")

type GetByCheckoutKeyFilter struct {
	CheckoutKey string
}

// GetByCheckoutKeyOutput carries the owner, so a key sent by someone else is refused.
type GetByCheckoutKeyOutput struct {
	ID       string `db:"id"`
	TenantID string `db:"tenant_id"`
	UserID   string `db:"user_id"`
}

// PatchFilter requires the ID. The other fields are the state the change requires.
type PatchFilter struct {
	ID     string
	Status subscription.Status
	Amount uint
	// HasExternalPaymentID set to False matches only subscriptions not tried at the provider yet.
	HasExternalPaymentID filter.Bool
	// ExternalPaymentIDUnsetOr matches a subscription with no charge at the provider yet or with this one.
	ExternalPaymentIDUnsetOr string
}

type PatchValues struct {
	Status            *subscription.Status
	ExternalPaymentID *string
	PaidAt            *time.Time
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
	Amount              uint                `db:"amount"                json:"amount"`
	PaidAt              *time.Time          `db:"paid_at"               json:"paidAt,omitempty"`
	// ExternalPaymentID is the provider's charge: the customer never sees it.
	ExternalPaymentID *string   `db:"external_payment_id" json:"-"`
	CreatedAt         time.Time `db:"created_at"          json:"createdAt"`
}

type ChangeFilter struct {
	ID       string
	TenantID string
	UserID   string
	// Now is the instant of the change. Only the deliveries around it and after it are loaded.
	Now time.Time
}

// State is a locked subscription. Edit Status, AutoRenew, Items and Deliveries in place; the other fields are
// read-only.
type State struct {
	ID        string
	TenantID  string
	UserID    string
	Status    subscription.Status
	AutoRenew bool
	Items     []subscription.Item
	// Deliveries are the recent and the future ones, in order.
	Deliveries []subscription.Delivery

	Timezone            string
	CutoffOffsetMinutes uint16
	OrderLeadMinutes    uint16
	CreatedAt           time.Time

	maxAttempts uint8
}

// Item returns the item of the product, to be edited in place, or nil.
func (s *State) Item(productID string) *subscription.Item {
	for index := range s.Items {
		if s.Items[index].ProductID == productID {
			return &s.Items[index]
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
	Amount    uint                `db:"amount"     json:"amount"`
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
