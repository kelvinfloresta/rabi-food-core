package subscription_gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (g *PgxSubscriptionGatewayAdapter) GetByID(ctx context.Context, filter GetByIDFilter) (*GetByIDOutput, error) {
	b := sq.
		Select(
			"id", "tenant_id", "user_id", "status", "items", "notes", "cutoff_offset_minutes", "auto_renew",
			"amount", "paid_at", "external_payment_id", "created_at",
		).
		From("subscription.subscriptions").
		Where(sq.Eq{"id": filter.ID}).
		PlaceholderFormat(sq.Dollar)

	if filter.TenantID != "" {
		b = b.Where(sq.Eq{"tenant_id": filter.TenantID})
	}

	if filter.UserID != "" {
		b = b.Where(sq.Eq{"user_id": filter.UserID})
	}

	sql, args, err := b.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: build query: %w", errs.ErrSubscriptionReadFailed, err)
	}

	rows, err := g.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrSubscriptionReadFailed, err)
	}

	found, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[GetByIDOutput])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrSubscriptionReadFailed, err)
	}

	return &found, nil
}
