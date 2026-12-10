package subscription_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/database"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
)

func (g *PgxSubscriptionGatewayAdapter) Paginate(
	ctx context.Context,
	filter PaginateFilter,
	paginate database.PaginateInput,
) (PaginateOutput, error) {
	base := sq.Select().From("subscription.subscriptions").PlaceholderFormat(sq.Dollar)

	if filter.TenantID != "" {
		base = base.Where(sq.Eq{"tenant_id": filter.TenantID})
	}

	if filter.UserID != "" {
		base = base.Where(sq.Eq{"user_id": filter.UserID})
	}

	if filter.Status != "" {
		base = base.Where(sq.Eq{"status": filter.Status})
	}

	countSQL, countArgs, err := base.Column("COUNT(*)").ToSql()
	if err != nil {
		return PaginateOutput{}, fmt.Errorf("%w: build count: %w", errs.ErrSubscriptionListFailed, err)
	}

	dataSQL, dataArgs, err := base.
		Columns("id", "tenant_id", "user_id", "status", "items", "auto_renew", "amount", "created_at").
		OrderBy("created_at DESC", "id DESC").
		Limit(uint64(paginate.PageSize)).
		Offset(uint64(paginate.Offset())).
		ToSql()
	if err != nil {
		return PaginateOutput{}, fmt.Errorf("%w: build query: %w", errs.ErrSubscriptionListFailed, err)
	}

	data, count, err := database.Paginate[PaginateData](
		ctx, g.DB.Pool,
		countSQL, countArgs,
		dataSQL, dataArgs,
	)
	if err != nil {
		return PaginateOutput{}, fmt.Errorf("%w: %w", errs.ErrSubscriptionListFailed, err)
	}

	return PaginateOutput{
		Data:     data,
		MaxPages: paginate.CalcMaxPages(count),
	}, nil
}
