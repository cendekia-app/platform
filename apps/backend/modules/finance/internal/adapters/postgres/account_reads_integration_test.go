//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func TestAccountHistory(t *testing.T) {
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true})
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	pool, err := db.OpenPool(ctx, d.AppURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	clock := value.SystemClock{}
	day := value.Today(clock)
	r := postgres.NewSavingsRepository(pool, clock)
	clearFixture(t, d.Owner, unit, r)
	a, err := r.Open(ctx, value.NewID(), day, "open")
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
		var journal value.ID
		for range 3 {
			journal, err = book.Post(ctx, tx, ledger.Journal{Source: ledger.SourceTellerDeposit, SourceRef: value.NewID(), On: day, RecordedBy: value.NewID(), Postings: []ledger.Posting{{Account: cash, Amount: 5000}, {Account: a.LedgerAccountID, Amount: -5000}}})
			if err != nil {
				return err
			}
		}
		_, err = book.Reverse(ctx, tx, journal, "Setoran tercatat ganda", day, ledger.Approval{CorrectionID: value.NewID(), ApprovedBy: value.NewID(), RequestedBy: value.NewID()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	multi := tenancy.With(t.Context(), tenancy.Scope{Foundation: value.NewID(), Units: []value.ID{value.NewID(), unit}})
	if got, err := r.FindAccounts(multi, application.AccountFilter{}); err != nil || len(got) != 0 {
		t.Errorf("multi-unit list returned %d accounts: %v", len(got), err)
	}
	other := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()})
	foreign, err := r.FindAccounts(other, application.AccountFilter{ID: a.ID})
	if err != nil || len(foreign) != 0 {
		t.Fatalf("foreign accounts: %d, %v", len(foreign), err)
	}
	if page, err := r.History(other, a.LedgerAccountID, value.Date{}, value.Date{}, ledger.Page{}); err == nil || len(page.Items) != 0 {
		t.Fatalf("foreign history: %d, %v", len(page.Items), err)
	}
	read := tenancy.With(t.Context(), tenancy.Scope{Unit: unit})
	rows, err := r.FindAccounts(read, application.AccountFilter{ID: a.ID})
	if err != nil || len(rows) != 1 || rows[0].Balance != 10000 {
		t.Fatalf("balance: %v %v", rows, err)
	}
	for _, tc := range []struct {
		student value.ID
		want    int
	}{{a.StudentID, 1}, {value.NewID(), 0}} {
		got, err := r.FindAccounts(read, application.AccountFilter{Students: []value.ID{tc.student}})
		if err != nil || len(got) != tc.want {
			t.Fatalf("roster filter returned %d, want %d: %v", len(got), tc.want, err)
		}
	}
	page, err := r.History(read, a.LedgerAccountID, value.Date{}, value.Date{}, ledger.Page{})
	if err != nil || len(page.Items) != 4 {
		t.Fatalf("history %d %v", len(page.Items), err)
	}
	for i, want := range []value.Rupiah{10000, 15000, 10000, 5000} {
		m := page.Items[i]
		staff, _, _, err := r.MovementDetails(read, m)
		if err != nil || staff == (value.ID{}) {
			t.Fatalf("recorder %d: %v", i, err)
		}
		if m.BalanceAfter != want || (i == 0 && (m.Change != -5000 || m.Source != ledger.SourceReversal)) {
			t.Fatalf("movement %d: %v", i, m)
		}
	}
}
