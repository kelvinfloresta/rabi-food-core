package payment_gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxProfileGatewayAdapter) GetByUserID(ctx context.Context, userID string) (*GetByUserIDOutput, error) {
	sql, args, err := sq.
		Select("user_id", "provider_customer_id", "provider_payment_method_id").
		From("payment.payment_profiles").
		Where(sq.Eq{"user_id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: build query: %w", errs.ErrPaymentProfileReadFailed, err)
	}

	rows, err := g.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentProfileReadFailed, err)
	}

	found, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[GetByUserIDOutput])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrPaymentProfileReadFailed, err)
	}

	return &found, nil
}
