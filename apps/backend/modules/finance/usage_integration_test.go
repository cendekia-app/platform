//go:build integration

package finance_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

func TestUsageConsoleReadOnly(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	pg.Migrate(t, d.OwnerURL, finance.Module)
	ctx := t.Context()
	app, err := db.OpenPool(ctx, d.AppURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	console, err := db.OpenConsolePool(ctx, d.ConsoleURL, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer console.Pool.Close()
	a, b := value.NewID(), value.NewID()
	const insert = `INSERT INTO finance.pilot_usage_week(week_start,open_days,treasurers_total,treasurers_active,homeroom_total,homeroom_active,deposits_count,deposits_total,daily_closes,unexplained_differences,computed_at)
 VALUES ('2027-01-11',0,1,0,0,0,0,0,0,0,now())`
	for _, id := range []value.ID{a, b} {
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: id, Write: true})
		if err := db.InTenantBatch(scoped, app, func(batch *pgx.Batch) { batch.Queue(insert) }); err != nil {
			t.Fatal(err)
		}
	}
	var visible []value.ID
	read := func(batch *pgx.Batch) {
		batch.Queue("SELECT unit_id FROM finance.pilot_usage_week").Query(func(rows pgx.Rows) error {
			var err error
			visible, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
			return err
		})
	}
	if err := db.InTenantBatch(tenancy.With(ctx, tenancy.Scope{Unit: a}), app, read); err != nil || len(visible) != 1 || visible[0] != a {
		t.Fatalf("unit read: %d %v", len(visible), err)
	}
	ctx = tenancy.WithConsole(ctx)
	if err := db.InConsoleBatch(ctx, console.Pool, read); err != nil || len(visible) != 2 {
		t.Fatalf("console read: %d %v", len(visible), err)
	}
	for _, sql := range []string{insert, "UPDATE finance.pilot_usage_week SET open_days=1", "DELETE FROM finance.pilot_usage_week"} {
		err := db.InConsoleBatch(ctx, console.Pool, func(batch *pgx.Batch) { batch.Queue(sql) })
		var denied *pgconn.PgError
		if !errors.As(err, &denied) || denied.Code != "42501" {
			t.Fatalf("console write: %v", err)
		}
	}
}
