package payment_gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
)

func (g *PgxProfileGatewayAdapter) Upsert(ctx context.Context, input UpsertInput) error {
	now := time.Now().UTC()

	// COALESCE keeps a field the input leaves nil, so setting the card never erases the customer, or the reverse.
	sql, args, err := sq.
		Insert("payment.payment_profiles").
		Columns("user_id", "provider_customer_id", "provider_payment_method_id", "created_at", "updated_at").
		Values(input.UserID, input.ProviderCustomerID, input.ProviderPaymentMethodID, now, now).
		Suffix(`ON CONFLICT (user_id) DO UPDATE SET
			provider_customer_id       = COALESCE(EXCLUDED.provider_customer_id, payment_profiles.provider_customer_id),
			provider_payment_method_id = COALESCE(EXCLUDED.provider_payment_method_id,
				payment_profiles.provider_payment_method_id),
			updated_at                 = EXCLUDED.updated_at`).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("%w: build query: %w", errs.ErrPaymentProfileSaveFailed, err)
	}

	_, err = g.DB.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrPaymentProfileSaveFailed, err)
	}

	return nil
}
