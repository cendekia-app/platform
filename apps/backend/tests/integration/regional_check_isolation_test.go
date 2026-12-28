//go:build integration

package integration

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// TestRegionalCheckIsolation proves another unit can neither read nor write finance.regional_check.
func TestRegionalCheckIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB := value.NewID(), value.NewID()

	// asUnit runs stmt as the application role, writing to unit; it returns the
	// rows the unit then sees and the statement's error.
	asUnit := func(unit value.ID, stmt string, args ...any) (int, error) {
		t.Helper()
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.unit_id', $1, true)`, unit.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, stmt, args...); err != nil {
			return 0, err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM finance.regional_check`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	const insert = `INSERT INTO finance.regional_check
 (id,unit_id,checked_on,review_by,region,authority,scope,outcome,sources,recorded_by,submission_key)
 VALUES ($1,$2,current_date,current_date+7,'Kabupaten Cirebon','Dinas Pendidikan',
 'school_held_voluntary_savings','no_ban_found','Dokumen peraturan daerah',$3,'test')`
	console, err := pgxpool.New(ctx, d.ConsoleURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(console.Close)
	if _, err := console.Exec(ctx, insert, value.NewID(), unitA, value.NewID()); err == nil || !strings.Contains(err.Error(), "row-level security") {
		t.Fatal("console without scope", err)
	}
	if _, err := d.Owner.Exec(ctx, insert, value.NewID(), unitA, value.NewID()); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{"UPDATE finance.regional_check SET outcome='ban_found'", "DELETE FROM finance.regional_check"} {
		if _, err := d.Owner.Exec(ctx, stmt); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Fatal("trigger", err)
		}
	}
	if _, err := asUnit(unitA, insert, value.NewID(), unitA, value.NewID()); err == nil {
		t.Fatal("unit granted its own clearance")
	}
	if n, err := asUnit(unitA, "SELECT 1"); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, insert, value.NewID(), unitA, value.NewID()); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
}

type activationInputs struct {
	fx.In
	Guards  []entitlement.ActivationGuard `group:"entitlement.guards"`
	Finance finance.Service
	Seeder  entitlement.Seeder
}

func TestRegionalActivation(t *testing.T) {
	t.Parallel()
	ctx := tenancy.WithActor(tenancy.WithConsole(t.Context()), tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "seeder"})
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, org.Module, audit.Module, finance.Module, entitlement.Module)
	unit := value.NewID()
	foundation := value.NewID()
	seedOrgUnits(t, d.Owner, foundation, unit)
	if _, err := d.Owner.Exec(ctx, "UPDATE org.unit SET regency=$1 WHERE id=$2", finance.SeedRegion, unit); err != nil {
		t.Fatal(err)
	}
	var in activationInputs
	a := fx.New(app.Kernel(ctx, testConfig(d.ConsoleURL), slog.New(slog.DiscardHandler)), org.Module, audit.Module, finance.Module, entitlement.Module, fx.Invoke(func(v activationInputs) { in = v }))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(ctx)), nil })
	if len(in.Guards) != 1 || in.Guards[0].Module() != finance.Name {
		t.Fatal("missing finance activation guard")
	}
	today := value.Today(value.SystemClock{})
	assertAllowed := func(want bool) {
		t.Helper()
		ok, err := in.Finance.SavingsCleared(ctx, unit)
		if err != nil || ok != want {
			t.Fatal("savings", ok, err)
		}
		err = in.Guards[0].Allow(ctx, unit, today)
		var refusal *entitlement.GuardRefusal
		if (want && err != nil) || (!want && (!errors.As(err, &refusal) || refusal.Code != "savings-not-cleared")) {
			t.Fatal("activation", err)
		}
	}
	assertAllowed(false)
	var refusal *entitlement.GuardRefusal
	if err := in.Seeder.Seed(ctx, foundation, unit); !errors.As(err, &refusal) || refusal.Code != "savings-not-cleared" {
		t.Fatal("unguarded seed", err)
	}
	var problem *app.ProblemDetails
	if !errors.As(refusal, &problem) || problem.Status != 409 || problem.Type != "https://cendekia.app/problems/savings-not-cleared" {
		t.Fatal("refusal problem", problem)
	}
	var writes int
	if err := d.Owner.QueryRow(ctx, "SELECT (SELECT count(*) FROM entitlement.activation)+(SELECT count(*) FROM entitlement.agreement)").Scan(&writes); err != nil || writes != 0 {
		t.Fatal("partial activation", writes, err)
	}
	for range 2 {
		if err := in.Finance.SeedRegionalCheck(ctx, unit); err != nil {
			t.Fatal(err)
		}
	}
	assertAllowed(true)
	if err := in.Seeder.Seed(ctx, foundation, unit); err != nil {
		t.Fatal(err)
	}
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM entitlement.activation WHERE module='finance' AND unit_id=$1", unit).Scan(&writes); err != nil || writes != 1 {
		t.Fatal("missing activation", writes, err)
	}
	id, err := in.Finance.RegionalClearance(ctx, unit, today)
	if err != nil {
		t.Fatal(err)
	}
	var entries, events int
	if err := d.Owner.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND target_id=$2 AND action='finance.regional_check.create'),
 (SELECT count(*) FROM finance.outbox WHERE unit_id=$1 AND name='finance.regional_check_recorded')`, unit, id).Scan(&entries, &events); err != nil || entries != 1 || events != 1 {
		t.Fatal("audit and event", entries, events, err)
	}
	if _, err := d.Owner.Exec(ctx, "UPDATE org.unit SET regency='Kota Contoh' WHERE id=$1", unit); err != nil {
		t.Fatal(err)
	}
	assertAllowed(false)
}
