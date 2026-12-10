package subscription_gateway

import (
	"context"
	"database/sql"
	"time"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	"github.com/Rabi-IT/rabi-food-core/libs/database"
	"github.com/Rabi-IT/rabi-food-core/libs/database/filter"
)

type SubscriptionGateway interface {
	// Create writes the subscription with its payment. It returns errs.ErrCheckoutKeyUsed, writing nothing, when the
	// checkout key was already used.
	Create(ctx context.Context, input CreateInput) error
	GetByCheckoutKey(ctx context.Context, filter GetByCheckoutKeyFilter) (*GetByCheckoutKeyOutput, error)
	GetByID(ctx context.Context, filter GetByIDFilter) (*GetByIDOutput, error)
	// Patch returns false, changing nothing, when no subscription matches the filter.
	Patch(ctx context.Context, filter PatchFilter, values PatchValues) (bool, error)
	Paginate(ctx context.Context, filter PaginateFilter, paginate database.PaginateInput) (PaginateOutput, error)
	// ClaimCharges takes, in one statement, up to Limit pending subscriptions whose charge is due, and moves
	// their next_charge_at forward by Lease: a worker that crashes leaves them to the next run once it ends.
	// Rows another worker holds are skipped (FOR UPDATE SKIP LOCKED), never waited for.
	ClaimCharges(ctx context.Context, filter ClaimChargesFilter) ([]ClaimChargesOutput, error)
	// RecordChargeResults writes the outcome of many claimed charges in one statement, only on the subscriptions
	// still in the filter's status.
	RecordChargeResults(ctx context.Context, filter RecordChargeResultsFilter, results []RecordChargeResultsInput) error
	// List reads the subscriptions with what scheduling their deliveries needs: the tenant's timezone and the
	// cutoff, lead time and delivery attempts in force (the tenant's config over the subscription's own).
	List(ctx context.Context, filter ListFilter) ([]ListOutput, error)
	ListDeliveries(ctx context.Context, filter ListDeliveriesFilter) ([]ListDeliveriesOutput, error)
	// CreateDeliveries writes the subscription's items (with the cycles the deliveries take) and the deliveries
	// in one transaction, only while the subscription is as the filter says: it returns false, writing nothing,
	// when it changed since it was read (or when another run created the same delivery).
	CreateDeliveries(ctx context.Context, filter CreateDeliveriesFilter, input CreateDeliveriesInput) (bool, error)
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
	// The charge queue. NextChargeAt NULL (Valid false) takes the subscription out of it; LastChargeError NULL
	// clears the error.
	NextChargeAt    *sql.Null[time.Time]
	ChargeAttempts  *uint8
	LastChargeError *sql.Null[string]
}

// ClaimChargesFilter takes the subscriptions in Status whose next charge is due by Now.
type ClaimChargesFilter struct {
	Status subscription.Status
	Now    time.Time
	Lease  time.Duration
	Limit  uint64
}

type ClaimChargesOutput struct {
	ID                string  `db:"id"`
	TenantID          string  `db:"tenant_id"`
	UserID            string  `db:"user_id"`
	Amount            uint    `db:"amount"`
	ExternalPaymentID *string `db:"external_payment_id"`
	// ChargeAttempts counts this attempt.
	ChargeAttempts uint8 `db:"charge_attempts"`
}

// RecordChargeResultsFilter changes only the subscriptions still in Status: one paid in the meantime by the
// webhook is never put back in the queue.
type RecordChargeResultsFilter struct {
	Status subscription.Status
}

// RecordChargeResultsInput is the outcome of one claimed charge. NextChargeAt is the column's value: nil writes
// NULL, which takes the subscription out of the queue.
type RecordChargeResultsInput struct {
	SubscriptionID string
	NextChargeAt   *time.Time
	// Error is the code of the failure, empty (NULL) when the charge went through.
	Error string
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

// ListFilter selects by status; HasDeliveryDays keeps only the subscriptions with an active item that delivers
// on some weekday.
type ListFilter struct {
	Status          subscription.Status
	HasDeliveryDays bool
}

type ListOutput struct {
	ID           string              `db:"id"`
	Items        []subscription.Item `db:"items"`
	WeekdaysMask uint8               `db:"delivery_weekdays_mask"`
	CreatedAt    time.Time           `db:"created_at"`
	// UpdatedAt is the version read: CreateDeliveries writes only while it is the same.
	UpdatedAt           time.Time `db:"updated_at"`
	Timezone            string    `db:"timezone"`
	CutoffOffsetMinutes uint16    `db:"cutoff_offset_minutes"`
	OrderLeadMinutes    uint16    `db:"order_lead_minutes"`
	MaxAttemptsPerOrder uint8     `db:"max_attempts_per_order"`
}

// ListDeliveriesFilter reads the deliveries of many subscriptions at once, scheduled after ScheduledAfter.
type ListDeliveriesFilter struct {
	SubscriptionIDs []string
	ScheduledAfter  time.Time
}

type ListDeliveriesOutput struct {
	SubscriptionID string                      `db:"subscription_id"`
	ID             string                      `db:"id"`
	ScheduledDate  time.Time                   `db:"scheduled_date"`
	StartHour      uint8                       `db:"start_hour"`
	EndHour        uint8                       `db:"end_hour"`
	CutoffAt       time.Time                   `db:"cutoff_at"`
	Items          []subscription.DeliveryItem `db:"items"`
	Status         subscription.DeliveryStatus `db:"status"`
}

// CreateDeliveriesFilter is the subscription as it was read: its status and its version (updated_at).
type CreateDeliveriesFilter struct {
	ID        string
	Status    subscription.Status
	UpdatedAt time.Time
}

type CreateDeliveriesInput struct {
	Items               []subscription.Item
	Deliveries          []subscription.Delivery
	MaxAttemptsPerOrder uint8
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
