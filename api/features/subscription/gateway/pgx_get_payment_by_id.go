package subscription_gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxSubscriptionGatewayAdapter) GetPaymentByID(
	ctx context.Context, filter GetPaymentByIDFilter,
) (*GetPaymentByIDOutput, error) {
	b := sq.
		Select("id", "subscription_id", "external_payment_id", "amount", "status").
		From("subscription.payments").
		Where(sq.Eq{"id": filter.ID}).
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

	payment, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[GetPaymentByIDOutput])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentReadFailed, err)
	}

	return &payment, nil
}
