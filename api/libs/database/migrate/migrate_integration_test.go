package migrate_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/Rabi-IT/rabi-food-core/config"
	"github.com/Rabi-IT/rabi-food-core/fixtures"
	"github.com/Rabi-IT/rabi-food-core/libs/database"
	"github.com/Rabi-IT/rabi-food-core/libs/database/migrate"
)

type MigrateSuite struct {
	suite.Suite

	app *fixtures.Api
	db  *sql.DB
	m   *migrate.Migrator
}

func (t *MigrateSuite) SetupSuite() {
	t.app = fixtures.NewApi()
	t.app.Start(t.T())

	db, err := sql.Open("pgx", database.DSN(config.Database))
	t.Require().NoError(err)
	t.db = db

	t.m, err = migrate.New(db)
	t.Require().NoError(err)
}

func (t *MigrateSuite) TearDownSuite() {
	t.Require().NoError(t.db.Close())
}

func TestMigrateSuite(t *testing.T) {
	suite.Run(t, new(MigrateSuite))
}

// A release can be rolled back and applied again: every migration's down undoes its up.
func (t *MigrateSuite) Test_RollBackAndReapply() {
	ctx := context.Background()

	latest := t.m.Latest()

	rolledBack, err := t.m.DownTo(ctx, 0)
	t.Require().NoError(err)
	t.EqualValues(latest, rolledBack)

	applied, err := t.m.Up(ctx)
	t.Require().NoError(err)
	t.EqualValues(latest, applied)

	version, err := t.m.Version(ctx)
	t.Require().NoError(err)
	t.Equal(latest, version)
}

// The dashboards' login reads the analytics views and nothing else (decision 010).
func (t *MigrateSuite) Test_GrantDashboardReader() {
	ctx := context.Background()
	t.Require().NoError(t.m.GrantDashboardReader(ctx, "reader's 'quoted' password"))
	// Granting again, as every release does, keeps working.
	t.Require().NoError(t.m.GrantDashboardReader(ctx, "reader's 'quoted' password"))

	reader := *config.Database
	reader.User = "grafana_reader"
	reader.Password = "reader's 'quoted' password"
	db, err := sql.Open("pgx", database.DSN(&reader))
	t.Require().NoError(err)
	defer func() { _ = db.Close() }()

	_, err = db.ExecContext(ctx, "SELECT count(*) FROM analytics.tenants")
	t.Require().NoError(err)

	_, err = db.ExecContext(ctx, "SELECT count(*) FROM catalog.products")
	t.Require().Error(err)
}

func (t *MigrateSuite) Test_Seed() {
	ctx := context.Background()
	fixtures.CleanDatabase(t.T())
	defer fixtures.CleanDatabase(t.T())

	t.Require().NoError(t.m.Seed(ctx))

	var tenants int
	t.Require().NoError(t.db.QueryRowContext(ctx, "SELECT count(*) FROM iam.tenants").Scan(&tenants))
	t.Positive(tenants)
}

// A run that fails halfway reports what it already committed: that decides between rolling back and
// restoring the snapshot.
func (t *MigrateSuite) Test_PartialFailureReportsCommittedMigrations() {
	ctx := context.Background()
	_, err := t.db.ExecContext(ctx, "CREATE VIEW public.blocks_rollback AS SELECT id FROM subscription.subscriptions")
	t.Require().NoError(err)
	defer func() {
		_, err := t.db.ExecContext(ctx, "DROP VIEW IF EXISTS public.blocks_rollback")
		t.Require().NoError(err)
		_, err = t.m.Up(ctx)
		t.Require().NoError(err)
	}()

	// Every migration above 00007 rolls back; 00007 cannot drop a table the view depends on.
	const blocked = 7
	latest := t.m.Latest()
	rolledBack, err := t.m.DownTo(ctx, blocked-1)
	t.Require().Error(err)
	t.EqualValues(latest-blocked, rolledBack)

	version, err := t.m.Version(ctx)
	t.Require().NoError(err)
	t.EqualValues(blocked, version)
}
