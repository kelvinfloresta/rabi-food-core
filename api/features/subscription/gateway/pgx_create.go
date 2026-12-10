package subscription_gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
)

func (g *PgxSubscriptionGatewayAdapter) Create(ctx context.Context, input CreateInput) error {
	now := time.Now().UTC()

	sql, args, err := sq.
		Insert("subscription.subscriptions").
		Columns(
			"id", "root_subscription_id", "tenant_id", "user_id", "items", "delivery_weekdays_mask", "notes",
			"cutoff_offset_minutes", "max_attempts_per_order", "status", "checkout_key", "amount",
			"created_at", "updated_at",
		).
		Values(
			input.ID, input.ID, input.TenantID, input.UserID, input.Items, subscription.WeekdaysMask(input.Items),
			input.Notes, input.CutoffOffsetMinutes, input.MaxAttemptsPerOrder, input.Status, input.CheckoutKey,
			input.Amount, now, now,
		).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("%w: build insert: %w", errs.ErrSubscriptionCreateFailed, err)
	}

	_, err = g.DB.Pool.Exec(ctx, sql, args...)
	// The checkout key is the only unique column a new subscription can repeat: its ID is new, and it has no
	// charge at the provider yet.
	if errs.IsUniqueViolation(err) {
		return fmt.Errorf("%w: %w", errs.ErrCheckoutKeyUsed, err)
	}
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrSubscriptionCreateFailed, err)
	}

	return nil
}
