package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

// Paginate executes count and data queries in parallel and scans results into []T. When one fails, the other
// is canceled.
func Paginate[T any](
	ctx context.Context,
	pool *pgxpool.Pool,
	countSQL string,
	countArgs []any,
	dataSQL string,
	dataArgs []any,
) ([]T, int64, error) {
	var (
		count int64
		rows  []T
	)

	// The group's context is canceled on the first error, stopping the other query in the database.
	eg, egCtx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		return pool.QueryRow(egCtx, countSQL, countArgs...).Scan(&count)
	})

	eg.Go(func() error {
		r, err := pool.Query(egCtx, dataSQL, dataArgs...)
		if err != nil {
			return err
		}

		rows, err = pgx.CollectRows(r, pgx.RowToStructByName[T])

		return err
	})

	err := eg.Wait()
	if err != nil {
		return nil, 0, err
	}

	return rows, count, nil
}
