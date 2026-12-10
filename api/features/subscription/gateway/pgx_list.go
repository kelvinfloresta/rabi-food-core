package subscription_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxSubscriptionGatewayAdapter) List(ctx context.Context, filter ListFilter) ([]ListOutput, error) {
	// The joins bring what a delivery's date and cutoff depend on; the tenant's config, when set, wins over the
	// values copied to the subscription at purchase.
	b := sq.
		Select(
			"s.id", "s.items", "s.delivery_weekdays_mask", "s.created_at", "s.updated_at", "t.timezone",
			"COALESCE(c.cutoff_offset_minutes, s.cutoff_offset_minutes) AS cutoff_offset_minutes",
			"COALESCE(c.order_lead_minutes, 0) AS order_lead_minutes",
			"COALESCE(c.max_attempts_per_order, s.max_attempts_per_order) AS max_attempts_per_order",
		).
		From("subscription.subscriptions s").
		Join("iam.tenants t ON t.id = s.tenant_id").
		LeftJoin("subscription.subscription_configs c ON c.tenant_id = s.tenant_id").
		PlaceholderFormat(sq.Dollar)

	if filter.Status != "" {
		b = b.Where(sq.Eq{"s.status": filter.Status})
	}

	if filter.HasDeliveryDays {
		b = b.Where("s.delivery_weekdays_mask <> 0")
	}

	sql, args, err := b.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: build query: %w", errs.ErrSubscriptionListFailed, err)
	}

	rows, err := g.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrSubscriptionListFailed, err)
	}

	subscriptions, err := pgx.CollectRows(rows, pgx.RowToStructByName[ListOutput])
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrSubscriptionListFailed, err)
	}

	return subscriptions, nil
}
