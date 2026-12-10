package subscription_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	"github.com/jackc/pgx/v5"
)

// The subquery locks the due rows and skips the ones another worker holds; the update moves them forward by the
// lease in the same statement, so the claim needs no transaction and no row is taken twice.
const claimChargesSQL = `
UPDATE subscription.subscriptions
SET next_charge_at = $1::timestamptz + $2 * INTERVAL '1 second',
	charge_attempts = charge_attempts + 1,
	updated_at = $1
WHERE id IN (
	SELECT id FROM subscription.subscriptions
	WHERE status = $3 AND next_charge_at <= $1
	ORDER BY next_charge_at
	LIMIT $4
	FOR UPDATE SKIP LOCKED
)
RETURNING id, tenant_id, user_id, amount, external_payment_id, charge_attempts`

func (g *PgxSubscriptionGatewayAdapter) ClaimCharges(
	ctx context.Context, filter ClaimChargesFilter,
) ([]ClaimChargesOutput, error) {
	rows, err := g.DB.Pool.Query(ctx, claimChargesSQL,
		filter.Now, filter.Lease.Seconds(), filter.Status, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrSubscriptionChargeClaimFailed, err)
	}

	claimed, err := pgx.CollectRows(rows, pgx.RowToStructByName[ClaimChargesOutput])
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrSubscriptionChargeClaimFailed, err)
	}

	return claimed, nil
}
