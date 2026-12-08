package database

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/Rabi-IT/rabi-food-core/config"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotConnected = errors.New("DATABASE_NOT_CONNECTED")

// PgxAdapter is the pgx implementation of the Database interface.
type PgxAdapter struct {
	Pool   *pgxpool.Pool
	config *config.DatabaseConfig
}

// NewPgx creates a new instance of PgxAdapter with the given database configuration.
func NewPgx(c *config.DatabaseConfig) Database {
	return &PgxAdapter{config: c}
}

// Connect establishes a connection pool to the database.
func (g *PgxAdapter) Connect(ctx context.Context) error {
	logger.Get(ctx).Info().Msg("Connecting to database: " + g.config.String())

	poolConfig, err := pgxpool.ParseConfig(DSN(g.config))
	if err != nil {
		return err
	}

	poolConfig.AfterConnect = scanTimestamptzInUTC
	// Bounds every statement, including work outside a request, which has no deadline of its own.
	statementTimeout := strconv.FormatInt(config.DBStatementTimeout.Milliseconds(), 10)
	poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = statementTimeout

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return err
	}

	g.Pool = pool

	return nil
}

// Start initializes the database connection.
func (g *PgxAdapter) Start(ctx context.Context) error {
	err := g.Connect(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	return nil
}

// Ping checks that the database accepts connections.
func (g *PgxAdapter) Ping(ctx context.Context) error {
	if g.Pool == nil {
		return ErrNotConnected
	}

	return g.Pool.Ping(ctx)
}

// Stop closes the database connection pool.
func (g *PgxAdapter) Stop() error {
	if g.Pool != nil {
		g.Pool.Close()
	}

	return nil
}

// scanTimestamptzInUTC makes timestamptz columns scan into UTC instead of time.Local, so the
// values read match the UTC ones written by the gateways regardless of the server timezone.
// It only changes the location of the returned time.Time, never the instant it represents.
func scanTimestamptzInUTC(_ context.Context, conn *pgx.Conn) error {
	typeMap := conn.TypeMap()

	timestamptz := &pgtype.Type{
		Name:  "timestamptz",
		OID:   pgtype.TimestamptzOID,
		Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC},
	}
	typeMap.RegisterType(timestamptz)
	typeMap.RegisterType(&pgtype.Type{
		Name:  "_timestamptz",
		OID:   pgtype.TimestamptzArrayOID,
		Codec: &pgtype.ArrayCodec{ElementType: timestamptz},
	})

	return nil
}

// DSN is the connection string for the configured database, as a URL: its parts are escaped, so any password
// parses, and pgx masks the password if the string ever appears in an error.
func DSN(d *config.DatabaseConfig) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   net.JoinHostPort(d.Host, d.Port),
		Path:   "/" + d.DatabaseName,
	}

	return u.String()
}
