//go:build integration

package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestStatementSnapshot(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true})
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	pool, err := db.OpenPool(ctx, d.AppURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	clock := value.FixedClock{T: time.Date(2027, 12, 31, 1, 0, 0, 0, time.UTC)}
	from := value.Today(clock).AddDays(-364)
	r := postgres.NewSavingsRepository(pool, clock)
	clearFixture(t, d.Owner, unit, r)
	a, err := r.Open(ctx, value.NewID(), from.AddDays(-1), "open")
	if err != nil {
		t.Fatal(err)
	}
	book := ledger.NewBook(pool, clock)
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		cash, err := book.EnsureAccount(ctx, tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: value.NewID()})
		if err != nil {
			return err
		}
		for i := -1; i < 201; i++ {
			_, err = book.Post(ctx, tx, ledger.Journal{Source: ledger.SourceTellerDeposit, SourceRef: value.NewID(), On: from.AddDays(i), RecordedBy: value.NewID(), Postings: []ledger.Posting{{Account: cash, Amount: 1000}, {Account: a.LedgerAccountID, Amount: -1000}}})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		first, last, count int
		opening, closing   value.Rupiah
	}{{0, 199, 200, 1000, 201000}, {0, 364, 201, 1000, 202000}, {202, 364, 0, 202000, 202000}} {
		opening, rows, err := r.Statement(ctx, a.LedgerAccountID, from.AddDays(tc.first), from.AddDays(tc.last))
		if err != nil || len(rows) != tc.count || opening != tc.opening {
			t.Fatalf("got %v %d %v want %+v", opening, len(rows), err, tc)
		}
		if len(rows) > 0 && (rows[len(rows)-1].BalanceAfter != tc.closing || rows[0].On != from) {
			t.Fatal("incorrect ledger order or closing balance")
		}
	}
	// Existing 201 rows plus 799 fit. One more exceeds the per-account print limit.
	for _, size := range []int{799, 1} {
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			cash, err := book.EnsureAccount(ctx, tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: value.NewID()})
			if err != nil {
				return err
			}
			for range size {
				if _, err := book.Post(ctx, tx, ledger.Journal{Source: ledger.SourceTellerDeposit, SourceRef: value.NewID(), On: from.AddDays(201), RecordedBy: value.NewID(), Postings: []ledger.Posting{{Account: cash, Amount: 1000}, {Account: a.LedgerAccountID, Amount: -1000}}}); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		_, rows, err := r.Statement(ctx, a.LedgerAccountID, from, from.AddDays(364))
		if size == 799 && (err != nil || len(rows) != 1000) {
			t.Fatalf("at limit: %d, %v", len(rows), err)
		}
		if size == 1 && (!errors.Is(err, domain.ErrPassbookRows) || rows != nil) {
			t.Errorf("over limit: %d, %v", len(rows), err)
		}
	}
	other := tenancy.With(ctx, tenancy.Scope{Unit: value.NewID()})
	if _, _, err := r.Statement(other, a.LedgerAccountID, from, from); err == nil {
		t.Fatal("foreign account visible")
	}
}
