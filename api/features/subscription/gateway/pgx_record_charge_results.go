package subscription_gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"
)

// One statement for every result: unnest turns the arrays into rows.
const recordChargeResultsSQL = `
UPDATE subscription.subscriptions AS s
SET next_charge_at = r.next_charge_at,
	last_charge_error = NULLIF(r.error, ''),
	updated_at = $4
FROM unnest($1::uuid[], $2::timestamptz[], $3::text[]) AS r(id, next_charge_at, error)
WHERE s.id = r.id AND s.status = $5`

func (g *PgxSubscriptionGatewayAdapter) RecordChargeResults(
	ctx context.Context, filter RecordChargeResultsFilter, results []RecordChargeResultsInput,
) error {
	if len(results) == 0 {
		return nil
	}

	ids := make([]string, 0, len(results))
	nextChargeAts := make([]*time.Time, 0, len(results))
	errorCodes := make([]string, 0, len(results))
	for _, result := range results {
		ids = append(ids, result.SubscriptionID)
		nextChargeAts = append(nextChargeAts, result.NextChargeAt)
		errorCodes = append(errorCodes, result.Error)
	}

	_, err := g.DB.Pool.Exec(ctx, recordChargeResultsSQL,
		ids, nextChargeAts, errorCodes, time.Now().UTC(), filter.Status)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrSubscriptionChargeRecordFailed, err)
	}

	return nil
}
