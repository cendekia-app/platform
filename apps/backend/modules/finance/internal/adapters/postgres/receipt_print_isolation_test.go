//go:build integration

package postgres_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestReceiptPrintIsolation(t *testing.T) {
	t.Parallel()
	ctx, repo, _, owner, ids := setup(t, 2)
	scope, _ := tenancy.From(ctx)
	var forced bool
	if err := owner.QueryRow(ctx, `SELECT relrowsecurity AND relforcerowsecurity FROM pg_class WHERE oid='finance.receipt_print'::regclass`).Scan(&forced); err != nil || !forced {
		t.Fatalf("forced RLS: %v, %v", forced, err)
	}
	a := &directory{staff: value.NewID(), class: value.NewID()}
	d, err := (postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: a, Numbers: a}).Submit(ctx, domain.Submission{CollectiveDeposit: deposit("isolation", ids), Class: a.class})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.MarkPrinted(ctx, []value.ID{d.Lines[0].Receipt}, "teacher"); err != nil {
		t.Fatal(err)
	}
	tx, err := owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, "SET LOCAL ROLE cendekia_app"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		unit value.ID
		want int
	}{{scope.Unit, 1}, {value.NewID(), 0}} {
		if _, err = tx.Exec(ctx, "SELECT set_config('app.unit_id',$1,true)", tc.unit.String()); err != nil {
			t.Fatal(err)
		}
		var n int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM finance.receipt_print").Scan(&n); err != nil || n != tc.want {
			t.Fatalf("visible prints: %d, want %d (%v)", n, tc.want, err)
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO finance.receipt_print(unit_id,receipt_id,printed_by) VALUES($1,$2,'other')`, scope.Unit, d.Lines[1].Receipt)
	var denied *pgconn.PgError
	if !errors.As(err, &denied) || denied.Code != "42501" {
		t.Fatalf("foreign print: %v", err)
	}
}
