//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// openIn reads open money as the application role would inside a rollover, whatever schema the caller works in.
func openIn(ctx context.Context, t *testing.T, pool *pgxpool.Pool, read func(context.Context, pgx.Tx, []value.ID) (postgres.OpenMoney, error), pupils []value.ID) postgres.OpenMoney {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE cendekia_app; SET LOCAL search_path=roster"); err != nil {
		t.Fatal(err)
	}
	open, err := read(ctx, tx, pupils)
	if err != nil {
		t.Fatal(err)
	}
	return open
}

// AC-007: a pupil's balance counts, another unit's does not, and nothing is written.
func TestOpenSavings(t *testing.T) {
	t.Parallel()
	ctx, store, _, owner, accounts := setup(t, 3)
	if _, _, err := store.RecordDeposit(ctx, deposit("k1", accounts[:2])); err != nil {
		t.Fatal(err)
	}
	rows, err := owner.Query(ctx, "SELECT student_id FROM finance.savings_account WHERE id=ANY($1)", accounts)
	if err != nil {
		t.Fatal(err)
	}
	pupils, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		t.Fatal(err)
	}
	if got := openIn(ctx, t, owner, postgres.OpenSavings, pupils); got.Pupils != 2 || got.Total != 10000 {
		t.Errorf("open savings = %+v, want 2 pupils and 10000", got)
	}
	other := tenancy.With(ctx, tenancy.Scope{Unit: value.NewID()})
	if got := openIn(other, t, owner, postgres.OpenSavings, pupils); got.Pupils != 0 || got.Total != 0 {
		t.Errorf("another unit reads %+v", got)
	}
}

func TestOpenFees(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 70000), &p, nil)
	if got := openIn(f.ctx, t, f.owner, postgres.OpenFees, []value.ID{f.student, value.NewID()}); got.Pupils != 1 || got.Total != 80003 {
		t.Errorf("open fees = %+v, want 1 pupil and 80003", got)
	}
}
