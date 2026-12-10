package subscription_gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

// CreateDeliveries takes no lock to read: the update of the items carries the version read (updated_at), so a
// subscription that changed in the meantime updates no row and the transaction writes nothing. The unique key
// (subscription_id, scheduled_date) refuses a delivery another run already created.
func (g *PgxSubscriptionGatewayAdapter) CreateDeliveries(
	ctx context.Context, filter CreateDeliveriesFilter, input CreateDeliveriesInput,
) (bool, error) {
	now := time.Now().UTC()

	updateSQL, updateArgs, err := sq.
		Update("subscription.subscriptions").
		Set("items", input.Items).
		Set("updated_at", now).
		Where(sq.Eq{"id": filter.ID, "status": filter.Status, "updated_at": filter.UpdatedAt}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("%w: build update: %w", errs.ErrSubscriptionChangeFailed, err)
	}

	insert := sq.
		Insert("subscription.subscription_deliveries").
		Columns("id", "subscription_id", "scheduled_date", "start_hour", "end_hour", "cutoff_at", "items", "status",
			"max_delivery_attempts", "created_at", "updated_at").
		PlaceholderFormat(sq.Dollar)
	for _, delivery := range input.Deliveries {
		insert = insert.Values(uuid.Must(uuid.NewV7()).String(), filter.ID, delivery.ScheduledDate, delivery.StartHour,
			delivery.EndHour, delivery.CutoffAt, delivery.Items, delivery.Status, input.MaxAttemptsPerOrder, now, now)
	}

	insertSQL, insertArgs, err := insert.ToSql()
	if err != nil {
		return false, fmt.Errorf("%w: build insert: %w", errs.ErrDeliveryChangeFailed, err)
	}

	tx, err := g.DB.Pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("%w: begin: %w", errs.ErrDeliveryChangeFailed, err)
	}
	defer tx.Rollback(context.Background())

	tag, err := tx.Exec(ctx, updateSQL, updateArgs...)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errs.ErrSubscriptionChangeFailed, err)
	}

	if tag.RowsAffected() == 0 {
		return false, nil
	}

	_, err = tx.Exec(ctx, insertSQL, insertArgs...)
	if errs.IsUniqueViolation(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%w: insert: %w", errs.ErrDeliveryChangeFailed, err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return false, fmt.Errorf("%w: commit: %w", errs.ErrDeliveryChangeFailed, err)
	}

	return true, nil
}
