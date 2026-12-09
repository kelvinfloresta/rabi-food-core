package subscription_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxSubscriptionGatewayAdapter) ListPayments(
	ctx context.Context, filter ListPaymentsFilter,
) ([]ListPaymentsOutput, error) {
	b := sq.
		Select("id", "kind", "amount", "status", "paid_at", "created_at").
		From("subscription.payments").
		Where(sq.Eq{"subscription_id": filter.SubscriptionID}).
		OrderBy("created_at", "id").
		PlaceholderFormat(sq.Dollar)

	if filter.TenantID != "" {
		b = b.Where(sq.Eq{"tenant_id": filter.TenantID})
	}

	if filter.UserID != "" {
		b = b.Where(sq.Eq{"user_id": filter.UserID})
	}

	sql, args, err := b.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: build query: %w", errs.ErrPaymentReadFailed, err)
	}

	rows, err := g.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentReadFailed, err)
	}

	payments, err := pgx.CollectRows(rows, pgx.RowToStructByName[ListPaymentsOutput])
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentReadFailed, err)
	}

	return payments, nil
}
