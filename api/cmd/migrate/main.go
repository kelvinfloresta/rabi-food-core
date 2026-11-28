// Command migrate changes the database schema. In production it runs as a one-off task inside the network
// that reaches the database, from the same image as the release.
//
//	migrate up              apply pending migrations, then set up the dashboards' login when its password is set
//	migrate version         log the last applied migration
//	migrate down-to <n>     roll back every migration above n
//	migrate seed            load the demo data (needs ALLOW_SEED=true)
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver

	"github.com/Rabi-IT/rabi-food-core/config"
	"github.com/Rabi-IT/rabi-food-core/libs/database"
	"github.com/Rabi-IT/rabi-food-core/libs/database/migrate"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
)

var (
	errUsage        = errors.New("usage: migrate up | version | down-to <version> | seed")
	errSeedDisabled = errors.New("seed writes demo data: set ALLOW_SEED=true to run it")
)

// result is what a run changed: how many migrations it applied or rolled back, and the version it left.
type result struct {
	changed int
	version int64
}

// main writes one line per run: the command, what it changed and, on failure, the cause.
func main() {
	args := os.Args[1:]
	l := logger.New().Logger().With().Str("command", strings.Join(args, " ")).Logger()

	res, err := run(context.Background(), args)
	if err != nil {
		l.Fatal().Err(err).Int("migrations_changed", res.changed).Int64("migration_version", res.version).
			Msg("Migration failed")
	}

	l.Info().Int("migrations_changed", res.changed).Int64("migration_version", res.version).Msg("Migration done")
}

func run(ctx context.Context, args []string) (result, error) {
	if len(args) == 0 {
		return result{}, errUsage
	}

	err := config.ValidateDatabase()
	if err != nil {
		return result{}, err
	}

	db, err := sql.Open("pgx", database.DSN(config.Database))
	if err != nil {
		return result{}, fmt.Errorf("open database: %w", err)
	}
	defer func() { _ = db.Close() }()

	m, err := migrate.New(db)
	if err != nil {
		return result{}, err
	}

	changed, err := runCommand(ctx, m, args)
	// Best effort: the version left behind matters most when the command failed.
	version, _ := m.Version(ctx)

	return result{changed: changed, version: version}, err
}

func runCommand(ctx context.Context, m *migrate.Migrator, args []string) (int, error) {
	switch args[0] {
	case "up":
		return up(ctx, m)
	case "version":
		return 0, nil
	case "down-to":
		return downTo(ctx, m, args[1:])
	case "seed":
		if os.Getenv("ALLOW_SEED") != "true" {
			return 0, errSeedDisabled
		}

		return 0, m.Seed(ctx)
	default:
		return 0, errUsage
	}
}

func up(ctx context.Context, m *migrate.Migrator) (int, error) {
	applied, err := m.Up(ctx)
	if err != nil {
		return applied, err
	}

	if config.GrafanaReaderPassword == "" {
		return applied, nil
	}

	return applied, m.GrantDashboardReader(ctx, config.GrafanaReaderPassword)
}

func downTo(ctx context.Context, m *migrate.Migrator, args []string) (int, error) {
	if len(args) != 1 {
		return 0, errUsage
	}

	target, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errUsage, err)
	}

	return m.DownTo(ctx, target)
}
