package gateway

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
)

func (g *PgxOrderGatewayAdapter) Delete(ctx context.Context, filter DeleteFilter) (bool, error) {
	b := sq.
		Update("commerce.orders").
		Set("deleted_at", time.Now().UTC()).
		Where("deleted_at IS NULL").
		Where(sq.Eq{"id": filter.ID}).
		PlaceholderFormat(sq.Dollar)

	if filter.UserID != "" {
		b = b.Where(sq.Eq{"user_id": filter.UserID})
	}
	if filter.TenantID != "" {
		b = b.Where(sq.Eq{"tenant_id": filter.TenantID})
	}

	sql, args, err := b.ToSql()
	if err != nil {
		return false, err
	}

	tag, err := g.DB.Pool.Exec(ctx, sql, args...)

	return tag.RowsAffected() > 0, err
}
