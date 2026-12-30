//go:build integration

package integration

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// TestConsoleIsolation derives the tenant inventory from the migrated catalog
// so new tables are checked even before their owners add fixtures.
func TestConsoleIsolation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	for _, url := range []string{d.AppURL, d.OwnerURL} {
		bad, err := db.OpenConsolePool(ctx, url, 1)
		if err != nil {
			t.Fatal(err)
		}
		err = bad.Pool.Ping(ctx)
		bad.Pool.Close()
		if !errors.Is(err, db.ErrUnsafeRole) {
			t.Fatalf("unsafe login: %v", err)
		}
	}
	console, err := db.OpenConsolePool(ctx, d.ConsoleURL, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer console.Pool.Close()
	f, u := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, u)
	seed := &pgx.Batch{}
	seed.Queue(`INSERT INTO finance.savings_account(id,unit_id,student_id) VALUES($1,$2,$3)`, value.NewID(), u, value.NewID())
	seed.Queue(`INSERT INTO finance.regional_check(id,unit_id,checked_on,review_by,region,authority,scope,outcome,sources,recorded_by,submission_key)
 VALUES($1,$2,current_date,current_date+7,'Contoh','Dinas','school_held_voluntary_savings','unresolved','Dokumen peraturan daerah',$3,'test')`, value.NewID(), u, value.NewID())
	seed.Queue(`INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
 VALUES($1,$2,'test','demo',100,current_date,current_date+1,'test')`, f, f)
	seed.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 VALUES($1,$2,$3,'finance',current_date,current_date+1,'test')`, value.NewID(), f, u)
	seed.Queue(`INSERT INTO entitlement.quota_check(id,unit_id,agreement_id,active_count,adding,allowed)
 VALUES($1,$2,$3,1,1,true)`, value.NewID(), u, f)
	seed.Queue(`INSERT INTO billing.support_ticket(id,foundation_id,unit_id,channel,category,reporter_role,summary,created_by,received_at)
 VALUES($1,$2,$3,'phone','other','operator','Synthetic request',$4,now())`, value.NewID(), f, u, value.NewID())
	if err := d.Owner.SendBatch(ctx, seed).Close(); err != nil {
		t.Fatal(err)
	}
	rows, err := d.Owner.Query(ctx, `SELECT n.nspname,c.relname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
 JOIN pg_attribute a ON a.attrelid=c.oid WHERE a.attname='unit_id' AND NOT a.attisdropped AND c.relkind IN ('r','p') ORDER BY 1,2`)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (pgx.Identifier, error) {
		var schema, table string
		e := r.Scan(&schema, &table)
		return pgx.Identifier{schema, table}, e
	})
	if err != nil || len(tables) < 10 {
		t.Fatalf("tenant inventory: %d %v", len(tables), err)
	}
	allowed := map[string]int{"entitlement.activation": 1, "entitlement.quota_check": 1, "finance.regional_check": 1, "billing.support_ticket": 1}
	scope := tenancy.WithConsole(tenancy.With(ctx, tenancy.Scope{Unit: u, Write: true}))
	for _, table := range tables {
		name := table[0] + "." + table[1]
		expected := allowed[name]
		err = db.InConsoleTx(scope, console.Pool, func(tx pgx.Tx) error {
			var count int
			if e := tx.QueryRow(ctx, "SELECT count(*) FROM "+table.Sanitize()).Scan(&count); e != nil {
				return e
			}
			if count != expected {
				return fmt.Errorf("read %d rows, expected %d", count, expected)
			}
			return nil
		})
		var denied *pgconn.PgError
		if err != nil && (expected != 0 || !errors.As(err, &denied) || denied.Code != "42501") {
			t.Errorf("%s: %v", name, err)
		}
		delete(allowed, name)
	}
	if len(allowed) != 0 {
		t.Errorf("untested exceptions: %v", allowed)
	}
	err = db.InConsoleTx(scope, console.Pool, func(tx pgx.Tx) error {
		_, e := tx.Exec(scope, "UPDATE billing.support_ticket SET foundation_id=foundation_id")
		return e
	})
	var immutable *pgconn.PgError
	if !errors.As(err, &immutable) || immutable.Code != "42501" {
		t.Fatalf("ticket foundation update: %v", err)
	}
	// One connection forces the next checkout to reuse the console session.
	var exposed bool
	err = console.Pool.QueryRow(ctx, `SELECT tenancy.console_scope() OR EXISTS(SELECT FROM billing.support_ticket)
 OR EXISTS(SELECT FROM entitlement.activation) OR EXISTS(SELECT FROM entitlement.quota_check)
 OR EXISTS(SELECT FROM finance.regional_check) OR has_table_privilege('billing.support_ticket','DELETE')`).Scan(&exposed)
	if err != nil || exposed {
		t.Fatalf("unscoped console: %v %v", exposed, err)
	}
	app, err := db.OpenPool(ctx, d.AppURL, "billing", 1)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	for _, table := range []string{"support_ticket", "support_transition", "console_idempotency", "client_report"} {
		var grant bool
		if e := app.QueryRow(ctx, `SELECT has_table_privilege($1,'SELECT,INSERT,UPDATE,DELETE')`, "billing."+table).Scan(&grant); e != nil || grant {
			t.Errorf("tenant grants on %s: %v %v", table, grant, e)
		}
	}
}
