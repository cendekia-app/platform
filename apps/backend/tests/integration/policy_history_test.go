//go:build integration

package integration

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// The values over a span are those of its first day and of each later day with a change, and agree with Policies.
func TestPoliciesBetween(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, setting.Module)

	var settings setting.Service
	fxApp := fx.New(
		app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)),
		setting.ProvidePolicies(setting.KeyDef{Key: "attendance.correction_school_days", Module: "attendance", Type: "integer", Default: int32(3), MinInteger: 1, MaxInteger: 10}),
		setting.Module,
		fx.Populate(&settings),
	)
	if err := fxApp.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := fxApp.Stop(stopCtx); err != nil {
			t.Errorf("stop app: %v", err)
		}
	})

	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	unit, other := value.NewID(), value.NewID()
	add := func(unit value.ID, days int, from, status string) {
		t.Helper()
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true})
		if err := db.InTenantTx(scoped, pool, "seed dated policy", func(tx db.TenantTx) error {
			_, err := tx.Exec(scoped, `INSERT INTO setting.policy_change(id,key,value,effective_from,status,reason,proposed_by,decided_by,decided_at)
 VALUES ($1,'attendance.correction_school_days',jsonb_build_object('integer',$2::int),$3,$4,'synthetic','operator','principal',now())`, value.NewID(), days, from, status)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	add(unit, 4, "2027-01-01", "approved") // replaced before the span begins
	add(unit, 5, "2027-01-20", "approved") // in force on the first day
	add(unit, 6, "2027-02-10", "approved")
	add(unit, 7, "2027-02-20", "proposed")
	add(unit, 8, "2027-03-05", "approved") // after the span
	add(other, 9, "2027-02-05", "approved")

	date := func(s string) value.Date {
		v, err := value.ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	tCtx := tenancy.With(ctx, tenancy.Scope{Subject: "operator", Unit: unit})
	const key = "attendance.correction_school_days"
	history, err := settings.PoliciesBetween(tCtx, []string{key}, date("2027-02-01"), date("2027-02-28"))
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].From != date("2027-02-01") || history[1].From != date("2027-02-10") {
		t.Fatalf("periods: %+v", history)
	}
	for day := date("2027-02-01"); !day.After(date("2027-02-28")); day = day.AddDays(1) {
		var over, one int32
		if err := history.On(day, map[string]any{key: &over}); err != nil {
			t.Fatal(err)
		}
		if err := settings.Policy(tCtx, key, day, &one); err != nil {
			t.Fatal(err)
		}
		if over != one {
			t.Errorf("%s: %d over the span, %d alone", day, over, one)
		}
	}
	var days int32
	if err := history.On(date("2027-01-31"), map[string]any{key: &days}); err == nil {
		t.Error("a day before the span was answered")
	}
}
