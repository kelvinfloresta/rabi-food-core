package subscription_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxSubscriptionGatewayAdapter) ListDeliveries(
	ctx context.Context, filter ListDeliveriesFilter,
) ([]ListDeliveriesOutput, error) {
	sql, args, err := sq.
		Select("subscription_id", "id", "scheduled_date", "start_hour", "end_hour", "cutoff_at", "items", "status").
		From("subscription.subscription_deliveries").
		Where(sq.Eq{"subscription_id": filter.SubscriptionIDs}).
		Where(sq.Gt{"scheduled_date": filter.ScheduledAfter}).
		OrderBy("subscription_id", "scheduled_date").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: build query: %w", errs.ErrDeliveryReadFailed, err)
	}

	rows, err := g.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrDeliveryReadFailed, err)
	}

	deliveries, err := pgx.CollectRows(rows, pgx.RowToStructByName[ListDeliveriesOutput])
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrDeliveryReadFailed, err)
	}

	return deliveries, nil
}
