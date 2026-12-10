package subscription_gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
)

func (g *PgxSubscriptionGatewayAdapter) UpsertConfig(
	ctx context.Context,
	tenantID string,
	input UpsertConfigInput,
) error {
	sql, args, err := sq.
		Insert("subscription.subscription_configs").
		Columns("tenant_id", "max_attempts_per_order", "discount_rules", "cutoff_offset_minutes", "order_lead_minutes",
			"is_open", "updated_at").
		Values(tenantID, input.MaxAttemptsPerOrder, input.DiscountRules, input.CutoffOffsetMinutes, input.OrderLeadMinutes,
			input.IsOpen, time.Now().UTC()).
		Suffix(`ON CONFLICT (tenant_id) DO UPDATE SET
			max_attempts_per_order  = EXCLUDED.max_attempts_per_order,
			discount_rules          = EXCLUDED.discount_rules,
			cutoff_offset_minutes   = EXCLUDED.cutoff_offset_minutes,
			order_lead_minutes        = EXCLUDED.order_lead_minutes,
			is_open                 = EXCLUDED.is_open,
			updated_at              = EXCLUDED.updated_at`).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("%w: build query: %w", errs.ErrConfigSaveFailed, err)
	}

	_, err = g.DB.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrConfigSaveFailed, err)
	}

	return nil
}
