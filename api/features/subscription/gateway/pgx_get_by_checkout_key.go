package subscription_gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxSubscriptionGatewayAdapter) GetByCheckoutKey(
	ctx context.Context, filter GetByCheckoutKeyFilter,
) (*GetByCheckoutKeyOutput, error) {
	sql, args, err := sq.
		Select("id", "tenant_id", "user_id").
		From("subscription.subscriptions").
		Where(sq.Eq{"checkout_key": filter.CheckoutKey}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: build query: %w", errs.ErrSubscriptionReadFailed, err)
	}

	rows, err := g.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrSubscriptionReadFailed, err)
	}

	found, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[GetByCheckoutKeyOutput])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrSubscriptionReadFailed, err)
	}

	return &found, nil
}
