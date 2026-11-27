package gateway

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"
)

func (g *PgxCategoryGatewayAdapter) Delete(ctx context.Context, filter DeleteFilter) (bool, error) {
	b := sq.
		Delete("catalog.categories").
		Where(sq.Eq{"id": filter.ID}).
		PlaceholderFormat(sq.Dollar)

	if filter.TenantID != "" {
		b = b.Where(sq.Eq{"tenant_id": filter.TenantID})
	}

	sql, args, err := b.ToSql()
	if err != nil {
		return false, fmt.Errorf("%w: %w", errs.ErrCategoryDeleteFailed, err)
	}

	tag, err := g.DB.Pool.Exec(context.WithoutCancel(ctx), sql, args...)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errs.ErrCategoryDeleteFailed, err)
	}

	return tag.RowsAffected() > 0, nil
}
