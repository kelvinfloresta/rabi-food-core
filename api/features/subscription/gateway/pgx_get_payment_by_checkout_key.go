package subscription_gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxSubscriptionGatewayAdapter) GetPaymentByCheckoutKey(
	ctx context.Context, filter GetPaymentByCheckoutKeyFilter,
) (*GetPaymentByCheckoutKeyOutput, error) {
	sql, args, err := sq.
		Select("id", "subscription_id", "tenant_id", "user_id").
		From("subscription.payments").
		Where(sq.Eq{"checkout_key": filter.CheckoutKey}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: build query: %w", errs.ErrPaymentReadFailed, err)
	}

	rows, err := g.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentReadFailed, err)
	}

	payment, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[GetPaymentByCheckoutKeyOutput])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentReadFailed, err)
	}

	return &payment, nil
}
