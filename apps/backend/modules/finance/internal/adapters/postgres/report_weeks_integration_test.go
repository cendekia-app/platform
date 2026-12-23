//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestSweepReports(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	clock := &value.FixedClock{T: time.Date(2027, 1, 11, 0, 0, 0, 0, time.UTC)}
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 1}
	log := slog.New(slog.DiscardHandler)
	if err := fx.New(app.Kernel(ctx, cfg, log), finance.Module, entitlement.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	cfg.DatabaseURL = d.ConsoleURL
	var seed entitlement.Seeder
	console := fx.New(app.Kernel(ctx, cfg, log), entitlement.Module, fx.Populate(&seed))
	if err := console.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := console.Stop(context.WithoutCancel(ctx)); err != nil {
			t.Error(err)
		}
	})
	units := []value.ID{value.NewID(), value.NewID(), value.NewID()}
	for _, unit := range units {
		if err := seed.Seed(tenancy.WithConsole(ctx), value.NewID(), unit); err != nil {
			t.Fatal(err)
		}
		if unit == units[2] {
			continue
		}
		if _, err := d.Owner.Exec(ctx, `INSERT INTO finance.ledger_account(id,unit_id,kind,holder_kind,normal_side)
 VALUES(gen_random_uuid(),$1,'suspense','unit','credit')`, unit); err != nil {
			t.Fatal(err)
		}
	}
	// Fail the first unit in UUID order so a premature return would starve both later units.
	if _, err := d.Owner.Exec(ctx, `ALTER TABLE finance.weekly_report ADD CONSTRAINT reject_first CHECK(unit_id <> '`+units[0].String()+`')`); err != nil {
		t.Fatal(err)
	}
	// Export retention also applies before the unit has any ledger accounts.
	if _, err := d.Owner.Exec(ctx, `INSERT INTO finance.report_export
 (id,unit_id,owner_subject,request_key,parameters,status,created_at,finished_at,delivery) VALUES
 (gen_random_uuid(),$1,'test','expired','{}','succeeded',$2::timestamptz-interval '8 days',$2::timestamptz-interval '7 days','old'),
 (gen_random_uuid(),$1,'test','fresh','{}','succeeded',$2,$2,'new'),
 (gen_random_uuid(),$1,'test','stuck','{}','running',$2::timestamptz-interval '2 hours',NULL,NULL)`, value.NewID(), clock.T); err != nil {
		t.Fatal(err)
	}
	cfg.DatabaseURL = d.WorkerURL
	var ent entitlement.Service
	worker := fx.New(app.Kernel(ctx, cfg, log), entitlement.Module, fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))), fx.Populate(&ent))
	if err := worker.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := worker.Stop(context.WithoutCancel(ctx)); err != nil {
			t.Error(err)
		}
	})
	pool, err := db.OpenPool(ctx, d.WorkerURL, finance.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	repo := postgres.NewSavingsRepository(pool, clock)
	clearFixture(t, d.Owner, units[2], repo)
	err = repo.SweepReports(ctx, ent)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "reject_first" {
		t.Fatalf("sweep: got %v, want first unit constraint failure", err)
	}
	assertWeek := func(unit value.ID) {
		t.Helper()
		var reports, events int
		if err := d.Owner.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM finance.weekly_report WHERE unit_id=$1 AND week_start=$2),
 (SELECT count(*) FROM finance.outbox WHERE unit_id=$1 AND name=$3)`, unit, application.LatestWeek(clock.T), domain.WeeklyReportReady).Scan(&reports, &events); err != nil {
			t.Fatal(err)
		}
		if reports != 1 || events != 1 {
			t.Errorf("got %d reports and %d events, want one each", reports, events)
		}
	}
	for _, unit := range units[1:] {
		assertWeek(unit)
	}
	if _, err := d.Owner.Exec(ctx, "ALTER TABLE finance.weekly_report DROP CONSTRAINT reject_first"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := repo.SweepReports(ctx, ent); err != nil {
			t.Fatal(err)
		}
	}
	for _, unit := range units {
		assertWeek(unit)
	}
	var matches int
	if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM finance.report_export WHERE
 (request_key='expired' AND delivery IS NULL AND deleted_at=$1) OR
 (request_key='fresh' AND delivery='new' AND deleted_at IS NULL) OR
 (request_key='stuck' AND status='failed' AND finished_at=$1)`, clock.T).Scan(&matches); err != nil {
		t.Fatal(err)
	}
	if matches != 3 {
		t.Errorf("got %d expected export states, want 3", matches)
	}
}

func TestAPIReportSweepDenied(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	api, err := db.OpenPool(ctx, d.AppURL, finance.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(api.Close)
	_, err = api.Exec(ctx, "SELECT * FROM report_sweep_units()")
	var denied *pgconn.PgError
	if !errors.As(err, &denied) || denied.Code != "42501" {
		t.Errorf("API lookup: got %v, want insufficient privilege", err)
	}
}
