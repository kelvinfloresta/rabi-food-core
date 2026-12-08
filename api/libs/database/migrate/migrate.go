// Package migrate applies the schema migrations and the database setup that comes with them.
package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"github.com/Rabi-IT/rabi-food-core/libs/database/migrations"
	"github.com/Rabi-IT/rabi-food-core/libs/database/seeds"
)

// Migrator runs the embedded migrations against one database.
type Migrator struct {
	db       *sql.DB
	provider *goose.Provider
}

// New prepares the migrations. Runs hold a database lock, so two releases never migrate at the same time.
func New(db *sql.DB) (*Migrator, error) {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, fmt.Errorf("migration lock: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS, goose.WithSessionLocker(locker))
	if err != nil {
		return nil, fmt.Errorf("goose provider: %w", err)
	}

	return &Migrator{db: db, provider: provider}, nil
}

// partialCount is how many migrations a failed run still committed: each one commits on its own, and the
// count tells whether to roll back or restore.
func partialCount(err error) int {
	if partial, ok := errors.AsType[*goose.PartialError](err); ok {
		return len(partial.Applied)
	}

	return 0
}

// Up applies every pending migration and returns how many ran, also when one fails.
func (m *Migrator) Up(ctx context.Context) (int, error) {
	results, err := m.provider.Up(ctx)
	if err != nil {
		return partialCount(err), fmt.Errorf("migrate up: %w", err)
	}

	return len(results), nil
}

// DownTo rolls back every migration above version and returns how many were rolled back, also when one fails.
func (m *Migrator) DownTo(ctx context.Context, version int64) (int, error) {
	results, err := m.provider.DownTo(ctx, version)
	if err != nil {
		return partialCount(err), fmt.Errorf("migrate down to %d: %w", version, err)
	}

	return len(results), nil
}

// Latest is the version of the newest migration.
func (m *Migrator) Latest() int64 {
	sources := m.provider.ListSources()
	if len(sources) == 0 {
		return 0
	}

	return sources[len(sources)-1].Version
}

// Version is the last applied migration.
func (m *Migrator) Version(ctx context.Context) (int64, error) {
	version, err := m.provider.GetDBVersion(ctx)
	if err != nil {
		return 0, fmt.Errorf("migration version: %w", err)
	}

	return version, nil
}

// Seed loads the demo data. Only for local development and load tests: it writes fixed IDs.
func (m *Migrator) Seed(ctx context.Context) error {
	_, err := m.db.ExecContext(ctx, seeds.SQL)
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}

	return nil
}

// GrantDashboardReader creates or updates the login the platform dashboards use, with the password from the
// secret store: no password lives in a migration. It may read only what analytics_reader grants.
func (m *Migrator) GrantDashboardReader(ctx context.Context, password string) error {
	steps := []struct {
		name string
		sql  string
	}{
		{"create role", `DO $$ BEGIN
			IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'grafana_reader') THEN
				CREATE ROLE grafana_reader LOGIN;
			END IF;
		END $$`},
		{"connection limit", `ALTER ROLE grafana_reader CONNECTION LIMIT 3`},
		{"statement timeout", `ALTER ROLE grafana_reader SET statement_timeout = '30s'`},
		{"grant analytics_reader", `GRANT analytics_reader TO grafana_reader`},
	}

	for _, step := range steps {
		_, err := m.db.ExecContext(ctx, step.sql)
		if err != nil {
			return fmt.Errorf("grant dashboard reader: %s: %w", step.name, err)
		}
	}

	// A role's password cannot be a bind parameter: format quotes it as a literal.
	var alter string
	err := m.db.QueryRowContext(ctx, `SELECT format('ALTER ROLE grafana_reader WITH LOGIN PASSWORD %L', $1::text)`,
		password).Scan(&alter)
	if err != nil {
		return fmt.Errorf("grant dashboard reader: format password: %w", err)
	}

	_, err = m.db.ExecContext(ctx, alter)
	if err != nil {
		return fmt.Errorf("grant dashboard reader: set password: %w", err)
	}

	return nil
}
