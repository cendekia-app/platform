//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestFeeIsolation(t *testing.T) {
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	ctx := t.Context()
	p, err := db.OpenPool(ctx, d.AppURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	var n int
	if err = d.Owner.QueryRow(ctx, `SELECT count(*) FROM pg_class WHERE relnamespace='finance'::regnamespace AND relkind='r' AND relname LIKE 'fee\_%' AND relrowsecurity AND relforcerowsecurity`).Scan(&n); err != nil || n != 27 {
		t.Fatalf("protected tables %d: %v", n, err)
	}
	unit, other := value.NewID(), value.NewID()
	scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true})
	foreign := tenancy.With(ctx, tenancy.Scope{Unit: other, Write: true})
	id := value.NewID()
	if err = db.InTenantBatch(scoped, p, func(b *pgx.Batch) {
		b.Queue("INSERT INTO fee_reminder(id,school_day,recipient_staff_id,invoice_count) VALUES($1,current_date,$2,1)", id, value.NewID())
	}); err != nil {
		t.Fatal(err)
	}
	if err = db.InTenantBatch(foreign, p, func(b *pgx.Batch) {
		b.Queue("SELECT count(*) FROM fee_reminder WHERE id=$1", id).QueryRow(func(r pgx.Row) error { return r.Scan(&n) })
	}); err != nil || n != 0 {
		t.Fatalf("foreign read %d: %v", n, err)
	}
	if err = db.InTenantBatch(foreign, p, func(b *pgx.Batch) {
		b.Queue("INSERT INTO fee_reminder(id,unit_id,school_day,recipient_staff_id,invoice_count) VALUES($1,$2,current_date,$3,1)", value.NewID(), unit, value.NewID())
	}); err == nil {
		t.Fatal("foreign insert")
	}
	if _, err = d.Owner.Exec(ctx, "DELETE FROM finance.fee_reminder WHERE id=$1", id); err == nil {
		t.Fatal("owner deleted evidence")
	}
}
