package subscription_gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
)

func (g *PgxSubscriptionGatewayAdapter) Patch(ctx context.Context, filter PatchFilter, values PatchValues) (bool, error) {
	b := sq.
		Update("subscription.subscriptions").
		Set("updated_at", time.Now().UTC()).
		Where(sq.Eq{"id": filter.ID}).
		PlaceholderFormat(sq.Dollar)

	if values.Status != nil {
		b = b.Set("status", *values.Status)
	}

	if values.ExternalPaymentID != nil {
		b = b.Set("external_payment_id", *values.ExternalPaymentID)
	}

	if values.PaidAt != nil {
		b = b.Set("paid_at", *values.PaidAt)
	}

	if values.NextChargeAt != nil {
		b = b.Set("next_charge_at", *values.NextChargeAt)
	}

	if values.ChargeAttempts != nil {
		b = b.Set("charge_attempts", *values.ChargeAttempts)
	}

	if values.LastChargeError != nil {
		b = b.Set("last_charge_error", *values.LastChargeError)
	}

	if filter.Status != "" {
		b = b.Where(sq.Eq{"status": filter.Status})
	}

	if filter.Amount != 0 {
		b = b.Where(sq.Eq{"amount": filter.Amount})
	}

	if !filter.HasExternalPaymentID.IsEmpty() {
		if filter.HasExternalPaymentID.Value() {
			b = b.Where(sq.NotEq{"external_payment_id": nil})
		} else {
			b = b.Where(sq.Eq{"external_payment_id": nil})
		}
	}

	if filter.ExternalPaymentIDUnsetOr != "" {
		b = b.Where(sq.Or{
			sq.Eq{"external_payment_id": nil},
			sq.Eq{"external_payment_id": filter.ExternalPaymentIDUnsetOr},
		})
	}

	sql, args, err := b.ToSql()
	if err != nil {
		return false, fmt.Errorf("%w: build update: %w", errs.ErrSubscriptionChangeFailed, err)
	}

	tag, err := g.DB.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errs.ErrSubscriptionChangeFailed, err)
	}

	return tag.RowsAffected() > 0, nil
}
