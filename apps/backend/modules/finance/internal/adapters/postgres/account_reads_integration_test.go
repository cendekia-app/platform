//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func TestAccountHistory(t *testing.T) {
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
	for range 2 {
		if err := r.Snapshot(ctx, application.LatestWeek(clock.Now())); err != nil {
			t.Fatal(err)
		}
	}
	weeks, err := r.Weeks(ctx, value.ID{})
	if err != nil || len(weeks) != 1 {
		t.Fatalf("weeks: %v %v", weeks, err)
	}
	for _, statement := range []string{"UPDATE weekly_report SET staff=staff", "DELETE FROM weekly_report"} {
		err := db.InTenantBatch(ctx, pool, func(b *pgx.Batch) { b.Queue(statement) })
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Fatalf("snapshot mutation: %v", err)
		}
	}
	if _, err := r.ReportClose(ctx, day, value.ID{}); !errors.Is(err, application.ErrNoClosedDay) {
		t.Fatalf("unlocked: %v", err)
	}
	testExportLimit(t, r, unit)
	period := application.ReportPeriod{From: day, To: day}
	if reports, err := r.ReportAccounts(other, period, a.ID, nil); err != nil || len(reports) != 0 {
		t.Fatalf("foreign report: %d, %v", len(reports), err)
	}
	reports, err := r.ReportAccounts(ctx, period, a.ID, nil)
	if err != nil || len(reports) != 1 {
		t.Fatalf("statement: %v %v", reports, err)
	}
	reported := reports[0]
	if reported.Totals != (application.ReportAmounts{Deposits: 15000, Corrections: -5000, Closing: 10000}) || len(reported.Postings) != 4 || reported.Postings[3].Balance != 10000 {
		t.Fatalf("statement including reversal: %+v", reported)
	}
	tomorrow := day.AddDays(1)
	for _, tc := range []struct {
		name  string
		scope context.Context
		on    value.Date
		want  application.ReportAmounts
		count int32
	}{
		{"the day of the movements", ctx, day, reported.Totals, 1},
		{"a later day", ctx, tomorrow, application.ReportAmounts{Opening: 10000, Closing: 10000}, 1},
		{"before the account opened", ctx, day.AddDays(-1), application.ReportAmounts{}, 0},
		{"another unit", other, day, application.ReportAmounts{}, 0},
	} {
		got, count, err := r.ReportTotals(tc.scope, application.ReportPeriod{From: tc.on, To: tc.on})
		if err != nil || got != tc.want || count != tc.count {
			t.Fatalf("totals on %s: %+v of %d accounts: %v", tc.name, got, count, err)
		}
	}
	dormant, err := r.DormantAccounts(ctx, day.AddDays(180), 180)
	if err != nil || len(dormant) != 1 || dormant[0].Days != 180 || dormant[0].Totals.Closing != 10000 {
		t.Fatalf("dormant: %v %v", dormant, err)
	}
	never, err := r.Open(ctx, value.NewID(), day, "never-moved")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		days int32
		want int
	}{{180, 1}, {90, 2}} {
		rows, err := r.DormantAccounts(ctx, day.AddDays(100), tc.days)
		if err != nil || len(rows) != tc.want || rows[0].ID != never.ID || rows[0].Last != nil {
			t.Fatalf("threshold %d: %+v %v", tc.days, rows, err)
		}
	}
	opening, err := r.ReportAccounts(ctx, application.ReportPeriod{From: tomorrow, To: tomorrow}, a.ID, nil)
	if err != nil || len(opening) != 1 || opening[0].Totals.Opening != 10000 || opening[0].Totals.Closing != 10000 || len(opening[0].Postings) != 0 {
		t.Fatalf("opening: %v %v", opening, err)
	}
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

func testExportLimit(t *testing.T, r *postgres.SavingsRepository, unit value.ID) {
	t.Helper()
	owner := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true, Subject: "owner"})
	type attempt struct {
		job application.Export
		err error
		key string
	}
	results := make(chan attempt, 4)
	for _, key := range []string{"one", "two", "three", "four"} {
		go func() {
			e, _, err := r.StartExport(owner, key, []byte("{}"))
			results <- attempt{e, err, key}
		}()
	}
	var started attempt
	var limited int
	for range 4 {
		a := <-results
		switch {
		case errors.Is(a.err, application.ErrExportLimit):
			limited++
		case a.err != nil:
			t.Error(a.err)
		default:
			started = a
		}
	}
	if limited != 1 {
		t.Fatalf("limited %d", limited)
	}
	e, replay, err := r.StartExport(owner, started.key, []byte("{}"))
	if err != nil || !replay || e.ID != started.job.ID {
		t.Fatalf("replay: %v %v", replay, err)
	}
	if err = r.FinishExport(owner, e.ID, []byte("test")); err != nil {
		t.Fatal(err)
	}
	other := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true, Subject: "other"})
	if _, err = r.ReadExport(other, e.ID, true); !errors.Is(err, application.ErrReportMissing) {
		t.Fatalf("wrong owner: %v", err)
	}
	e, err = r.ReadExport(owner, e.ID, true)
	if err != nil || string(e.File) != "test" || e.Finished == nil || e.AvailableUntil(*e.Finished) == nil || e.AvailableUntil(e.Finished.Add(15*time.Minute)) != nil {
		t.Fatalf("delivery: %v", err)
	}
}
