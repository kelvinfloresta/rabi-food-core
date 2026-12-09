package subscription_gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
)

func (g *PgxSubscriptionGatewayAdapter) PatchPayment(
	ctx context.Context, filter PatchPaymentFilter, values PatchPaymentValues,
) (bool, error) {
	b := sq.
		Update("subscription.payments").
		Set("updated_at", time.Now().UTC()).
		Where(sq.Eq{"id": filter.ID}).
		PlaceholderFormat(sq.Dollar)

	if values.ExternalPaymentID != nil {
		b = b.Set("external_payment_id", *values.ExternalPaymentID)
	}

	if filter.Status != "" {
		b = b.Where(sq.Eq{"status": filter.Status})
	}

	if !filter.HasExternalPaymentID.IsEmpty() {
		if filter.HasExternalPaymentID.Value() {
			b = b.Where(sq.NotEq{"external_payment_id": nil})
		} else {
			b = b.Where(sq.Eq{"external_payment_id": nil})
		}
	}

	sql, args, err := b.ToSql()
	if err != nil {
		return false, fmt.Errorf("%w: build update: %w", errs.ErrPaymentChangeFailed, err)
	}

	tag, err := g.DB.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errs.ErrPaymentChangeFailed, err)
	}

	return tag.RowsAffected() > 0, nil
}
