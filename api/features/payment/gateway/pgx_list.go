package payment_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxProfileGatewayAdapter) List(ctx context.Context, filter ListFilter) ([]ListOutput, error) {
	b := sq.
		Select("user_id", "provider_customer_id", "provider_payment_method_id").
		From("payment.payment_profiles").
		PlaceholderFormat(sq.Dollar)

	if len(filter.UserIDs) > 0 {
		b = b.Where(sq.Eq{"user_id": filter.UserIDs})
	}

	sql, args, err := b.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: build query: %w", errs.ErrPaymentProfileReadFailed, err)
	}

	rows, err := g.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentProfileReadFailed, err)
	}

	profiles, err := pgx.CollectRows(rows, pgx.RowToStructByName[ListOutput])
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentProfileReadFailed, err)
	}

	return profiles, nil
}
