package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Rabi-IT/rabi-food-core/config"
	domain "github.com/Rabi-IT/rabi-food-core/features/subscription"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	c "github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

type subscriptionFixture struct {
	URI                            string
	BackofficeURI                  string
	DEFAULT_DISCOUNT_RULE          g.DiscountRule
	DEFAULT_CUTOFF_OFFSET_MINUTES  uint16
	DEFAULT_ORDER_LEAD_MINUTES     uint16
	DEFAULT_MAX_ATTEMPTS_PER_ORDER uint8

	DEFAULT_TOTAL_CYCLES        uint
	DEFAULT_NOTES               string
	DEFAULT_DELIVERY_WEEKDAY    uint8
	DEFAULT_DELIVERY_START_HOUR uint8
	DEFAULT_DELIVERY_END_HOUR   uint8
}

var (
	Subscription = subscriptionFixture{
		URI:           "/subscription/",
		BackofficeURI: "/backoffice/subscription/",
		DEFAULT_DISCOUNT_RULE: g.DiscountRule{
			CyclesThreshold: 5,  //nolint:mnd
			Discount:        10, //nolint:mnd
		},
		DEFAULT_CUTOFF_OFFSET_MINUTES:  uint16(0),
		DEFAULT_ORDER_LEAD_MINUTES:     uint16(120), //nolint:mnd
		DEFAULT_MAX_ATTEMPTS_PER_ORDER: uint8(1),

		DEFAULT_TOTAL_CYCLES:        uint(1),
		DEFAULT_NOTES:               "Notes",
		DEFAULT_DELIVERY_WEEKDAY:    uint8(0),
		DEFAULT_DELIVERY_START_HOUR: uint8(10), //nolint:mnd
		DEFAULT_DELIVERY_END_HOUR:   uint8(12), //nolint:mnd
	}
)

func (subscriptionFixture) UpsertConfig(t *testing.T, input *g.UpsertConfigInput, auth RequestContext) {
	t.Helper()
	Body := input
	if Body == nil {
		Body = &g.UpsertConfigInput{
			MaxAttemptsPerOrder: Subscription.DEFAULT_MAX_ATTEMPTS_PER_ORDER,
			DiscountRules: []g.DiscountRule{
				Subscription.DEFAULT_DISCOUNT_RULE,
			},
			CutoffOffsetMinutes: Subscription.DEFAULT_CUTOFF_OFFSET_MINUTES,
			OrderLeadMinutes:    Subscription.DEFAULT_ORDER_LEAD_MINUTES,
		}
	}

	HTTP.NewClient(t, auth).
		PUT(Subscription.URI+"config").
		WithJSON(Body).
		Expect().
		StatusList(http.StatusOK, http.StatusCreated)
}

// GetConfig reads the public subscription config of a tenant.
func (subscriptionFixture) GetConfig(t *testing.T, tenantID string) g.GetConfigOutput {
	t.Helper()

	config := g.GetConfigOutput{}
	HTTP.NewClient(t, RequestContext{TenantID: tenantID}).
		GET(Subscription.URI + "config").
		Expect().
		Status(http.StatusOK).
		JSON().Decode(&config)

	return config
}

// Create subscribes as auth (owner or customer). A nil input subscribes to a new product of
// auth's tenant with the default delivery and cycles.
// It returns the subscription's ID.
func (subscriptionFixture) Create(t *testing.T, input *c.CreateInput, auth RequestContext) string {
	t.Helper()

	if input == nil {
		// Only tenant owners create products, so the product is created by an owner of auth's tenant.
		owner := Auth.TenantOwnerAuth(t, auth.TenantID, "")

		input = &c.CreateInput{
			CheckoutKey: uuid.Must(uuid.NewV7()).String(),
			Items: []c.CreateItemInput{
				{
					ProductID: Product.Create(t, nil, owner),
					Quantity:  1,
				},
			},
			DeliveryDays: []domain.DeliveryDay{
				{
					Weekday:   Subscription.DEFAULT_DELIVERY_WEEKDAY,
					StartHour: Subscription.DEFAULT_DELIVERY_START_HOUR,
					EndHour:   Subscription.DEFAULT_DELIVERY_END_HOUR,
				},
			},
			TotalCycles: Subscription.DEFAULT_TOTAL_CYCLES,
			Notes:       Subscription.DEFAULT_NOTES,
		}
	}

	id := HTTP.NewClient(t, auth).
		POST(Subscription.URI).
		WithJSON(input).
		Expect().
		Status(http.StatusCreated).
		Body().Raw()

	require.NotEmpty(t, id)

	return id
}

func (subscriptionFixture) GetByID(t *testing.T, id string, auth RequestContext) (g.GetByIDOutput, int) {
	t.Helper()
	found := g.GetByIDOutput{}

	obj := HTTP.NewClient(t, auth).
		GET(Subscription.URI + id).
		Expect().Status(http.StatusOK)

	response := obj.Raw()

	obj.JSON().Object().Decode(&found)

	err := response.Body.Close()
	require.NoError(t, err)

	return found, response.StatusCode
}

// Pay confirms the whole amount of a subscription, as Stripe does by webhook.
func (f subscriptionFixture) Pay(t *testing.T, subscriptionID string, auth RequestContext) {
	t.Helper()

	unpaid, _ := f.GetByID(t, subscriptionID, auth)
	amount := unpaid.Amount

	status := f.PaymentReceived(t, subscriptionID, amount)
	require.Equal(t, http.StatusOK, status)
}

// PaymentReceived sends the webhook Stripe sends when a payment succeeds, signed with the webhook secret and
// without any tenant header, as Stripe calls it. It returns the response status.
func (f subscriptionFixture) PaymentReceived(t *testing.T, subscriptionID string, amountCents uint) int {
	t.Helper()

	return f.PaymentReceivedAt(t, subscriptionID, amountCents, time.Now())
}

// PaymentReceivedAt sends the webhook of a payment Stripe confirmed at paidAt, as a retried event arrives late.
func (f subscriptionFixture) PaymentReceivedAt(
	t *testing.T, subscriptionID string, amountCents uint, paidAt time.Time,
) int {
	t.Helper()

	return f.paymentReceived(t, subscriptionID, amountCents, paidAt, config.StripeWebhookSecret)
}

// PaymentReceivedSignedWith sends the webhook signed with the given secret, to test forged events.
func (f subscriptionFixture) PaymentReceivedSignedWith(
	t *testing.T, subscriptionID string, amountCents uint, secret string,
) int {
	t.Helper()

	return f.paymentReceived(t, subscriptionID, amountCents, time.Now(), secret)
}

func (f subscriptionFixture) paymentReceived(
	t *testing.T, subscriptionID string, amountCents uint, paidAt time.Time, secret string,
) int {
	t.Helper()

	// A subscription never tried at Stripe has no charge yet.
	intentID := "pi_" + subscriptionID
	err := testDB.Pool.QueryRow(context.Background(),
		"SELECT COALESCE(external_payment_id, $2) FROM subscription.subscriptions WHERE id = $1",
		subscriptionID, intentID,
	).Scan(&intentID)
	if !errors.Is(err, pgx.ErrNoRows) {
		require.NoError(t, err)
	}

	return f.webhook(t, stripe.EventTypePaymentIntentSucceeded, map[string]any{
		"id":       intentID,
		"object":   "payment_intent",
		"amount":   amountCents,
		"metadata": map[string]string{"subscription_id": subscriptionID},
	}, paidAt, secret)
}

// CardSetUp sends the webhook Stripe sends when the client finishes setting up a card, after the bank's
// authentication. It returns the response status.
func (f subscriptionFixture) CardSetUp(t *testing.T, subscriptionID, userID, paymentMethodID string) int {
	t.Helper()

	return f.webhook(t, stripe.EventTypeSetupIntentSucceeded, map[string]any{
		"id":             "seti_" + subscriptionID,
		"object":         "setup_intent",
		"payment_method": paymentMethodID,
		"metadata":       map[string]string{"subscription_id": subscriptionID, "user_id": userID},
	}, time.Now(), config.StripeWebhookSecret)
}

// ChargeQueueOutput is where a subscription is in the charge queue.
type ChargeQueueOutput struct {
	NextChargeAt    *time.Time
	ChargeAttempts  int
	LastChargeError *string
}

// ChargeQueue reads where the subscription is in the charge queue. No route returns it.
func (subscriptionFixture) ChargeQueue(t *testing.T, subscriptionID string) ChargeQueueOutput {
	t.Helper()

	queue := ChargeQueueOutput{}
	err := testDB.Pool.QueryRow(context.Background(),
		"SELECT next_charge_at, charge_attempts, last_charge_error FROM subscription.subscriptions WHERE id = $1",
		subscriptionID,
	).Scan(&queue.NextChargeAt, &queue.ChargeAttempts, &queue.LastChargeError)
	require.NoError(t, err)

	return queue
}

func (subscriptionFixture) webhook(
	t *testing.T, eventType stripe.EventType, object map[string]any, createdAt time.Time, secret string,
) int {
	t.Helper()

	payload, err := json.Marshal(map[string]any{
		"id":          "evt_" + uuid.NewString(),
		"object":      "event",
		"created":     createdAt.Unix(),
		"api_version": stripe.APIVersion,
		"type":        eventType,
		"data":        map[string]any{"object": object},
	})
	require.NoError(t, err)

	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload: payload,
		Secret:  secret,
	})

	response := HTTP.DefaultClient(t).
		POST("/payment/webhook/stripe").
		WithHeader("Stripe-Signature", signed.Header).
		WithHeader("Content-Type", "application/json").
		WithBytes(payload).
		Expect().
		Raw()
	err = response.Body.Close()
	require.NoError(t, err)

	return response.StatusCode
}

// The cron jobs run with the instant they receive, so a test can be in any day.

func (subscriptionFixture) CreateDeliveries(t *testing.T, now time.Time) {
	t.Helper()
	err := cronSubscriptionCase.CreateDeliveries(jobContext(), now)
	require.NoError(t, err)
}

func jobContext() context.Context {
	return logger.WithWideEvent(context.Background(), &logger.WideEvent{})
}

// Deliveries reads the subscription's deliveries in order. No route returns them.
func (subscriptionFixture) Deliveries(t *testing.T, subscriptionID string) []domain.Delivery {
	t.Helper()

	rows, err := testDB.Pool.Query(context.Background(),
		`SELECT id, scheduled_date, start_hour, end_hour, cutoff_at, items, status
		FROM subscription.subscription_deliveries WHERE subscription_id = $1 ORDER BY scheduled_date`, subscriptionID)
	require.NoError(t, err)

	deliveries, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Delivery])
	require.NoError(t, err)

	return deliveries
}
