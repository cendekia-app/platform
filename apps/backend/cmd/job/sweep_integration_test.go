//go:build integration

package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

func TestNightlyRelay(t *testing.T) {
	ctx := t.Context()
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 2, RelayDatabaseURL: d.WorkerURL}
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, nil))
	if err := fx.New(app.Kernel(ctx, cfg, log), modules.All, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO finance.outbox (id,name,unit_id,occurred_at,payload)
 VALUES(gen_random_uuid(),'finance.synthetic',gen_random_uuid(),now()-interval '11 minutes','{}')`); err != nil {
		t.Fatal(err)
	}
	cfg.DatabaseURL = d.ReconcileURL
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	missing := cfg
	missing.ConsoleDatabaseURL = ""
	if err := sweep(ctx, missing, log); err == nil || !strings.Contains(err.Error(), "pilot-usage") {
		t.Fatalf("missing usage failure: %v", err)
	}
	var delivered bool
	if err := d.Owner.QueryRow(ctx, `SELECT published_at IS NOT NULL FROM finance.outbox WHERE name='finance.synthetic'`).Scan(&delivered); err != nil || !delivered {
		t.Fatalf("usage failure stopped the relay: %v", err)
	}
	if _, err := d.Owner.Exec(ctx, `WITH agreement AS (
 INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
 VALUES(gen_random_uuid(),gen_random_uuid(),'test','core_finance',1000,current_date-10,current_date+10,'test') RETURNING id)
 INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT gen_random_uuid(),id,gen_random_uuid(),'finance',current_date-10,current_date+delta,'test'
 FROM agreement CROSS JOIN unnest(ARRAY[-2,10]) delta`); err != nil {
		t.Fatal(err)
	}
	if err := sweep(ctx, cfg, log); err != nil {
		t.Fatal(err)
	}
	var weeks int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM finance.pilot_usage_week WHERE open_days=0").Scan(&weeks); err != nil || weeks != 2 {
		t.Fatalf("active unit without transactions: %d %v", weeks, err)
	}
	var done bool
	if err := d.Owner.QueryRow(ctx, "SELECT published_at IS NOT NULL FROM finance.outbox WHERE name='finance.synthetic'").Scan(&done); err != nil || !done || !strings.Contains(logs.String(), `"stale_rows":1`) {
		t.Fatalf("sweep: delivered %t, error %v", done, err)
	}
}

// A ledger that cannot be read must not stop the steps after it, such as retention.
func TestNightlyStepsRunAfterAFailure(t *testing.T) {
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.ReconcileURL, DBMaxConns: 2}
	err := reconcile(t.Context(), cfg, slog.New(slog.DiscardHandler))
	for _, step := range []string{"reconcile: ", "reconcile canteen", "reconcile coop"} {
		if err == nil || !strings.Contains(err.Error(), step) {
			t.Errorf("missing %q in %v", step, err)
		}
	}
}
