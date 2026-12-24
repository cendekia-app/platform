//go:build integration

package postgres_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	pgfees "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func TestFeeStatements(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	f.repo.Week = func(context.Context, value.Date) ([]int32, error) { return []int32{1, 2, 3, 4, 5}, nil }
	id := f.bill(t).InvoiceIDs[0]
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 50000), nil, nil)
	c := f.maker
	c.Permission = "finance.fee_aging.read"
	c.Read = true
	c.Operation = "getFeeAging"
	// The job runs on its own login, which reads no names or notes.
	job, e := db.OpenPool(t.Context(), f.reconcileURL, "finance", 2)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(job.Close)
	var logs bytes.Buffer
	nightly := func(day int) {
		t.Helper()
		clock := value.FixedClock{T: time.Date(2026, 12, day, 18, 0, 0, 0, time.UTC)}
		if e := pgfees.ReconcileFeesNightly(t.Context(), job, clock, slog.New(slog.NewJSONHandler(&logs, nil))); e != nil {
			t.Fatal(e)
		}
	}
	nightly(9)
	// A receipt's snapshot holds the pupil's name.
	var denied *pgconn.PgError
	if _, e := job.Exec(t.Context(), "SELECT snapshot FROM fee_receipt"); !errors.As(e, &denied) || denied.Code != "42501" {
		t.Fatalf("the job reads receipt snapshots: %v", e)
	}
	for _, on := range []string{"2026-12-09", "2026-12-10"} {
		c.Input = a.FeeAgingQuery{AsOf: on}
		raw, e := f.repo.ExecuteFee(f.ctx, c)
		var r a.FeeAging
		if e != nil || json.Unmarshal(raw, &r) != nil {
			t.Fatal(e)
		}
		if on == "2026-12-09" && (r.Total != 0 || r.Reconciliation != "matched") || on == "2026-12-10" && (r.Total != 100003 || r.Reconciliation != "pending") || r.ReconciledThrough == nil || *r.ReconciledThrough != "2026-12-09" {
			t.Fatal(r)
		}
	}
	c.Operation = "getFeeMonthlySummary"
	c.Input = a.FeeMonthlySummaryQuery{Month: "2026-12"}
	raw, e := f.repo.ExecuteFee(f.ctx, c)
	var m a.FeeMonthlySummary
	if e != nil || json.Unmarshal(raw, &m) != nil || m.ClosingReceivable != 100003 || m.CollectionsTotal != 50000 || m.Reconciliation != "matched" {
		t.Fatal(m, e)
	}
	state := func(on, want, through string) {
		t.Helper()
		c.Operation, c.Input = "getFeeAging", a.FeeAgingQuery{AsOf: on}
		raw, e := f.repo.ExecuteFee(f.ctx, c)
		var r a.FeeAging
		if e != nil || json.Unmarshal(raw, &r) != nil || r.Reconciliation != want || r.ReconciledThrough == nil || *r.ReconciledThrough != through {
			t.Fatal(on, want, r, e)
		}
	}
	nightly(10)
	state("2026-12-10", "matched", "2026-12-10")
	if strings.Contains(logs.String(), "ERROR") {
		t.Fatal(logs.String())
	}
	// A bill its journal does not know: the unit's report says so, that night
	// and on every later day until a check matches again.
	if _, e = f.owner.Exec(t.Context(), `ALTER TABLE finance.fee_invoice DISABLE TRIGGER USER;
UPDATE finance.fee_invoice SET gross_amount=gross_amount+1 WHERE id='`+id.String()+`'; ALTER TABLE finance.fee_invoice ENABLE TRIGGER USER`); e != nil {
		t.Fatal(e)
	}
	nightly(10)
	state("2026-12-10", "unmatched", "2026-12-10")
	if !strings.Contains(logs.String(), "fee reconciliation not matched") {
		t.Fatal(logs.String())
	}
}
func dateForFees(t *testing.T, s string) value.Date {
	t.Helper()
	d, e := value.ParseDate(s)
	if e != nil {
		t.Fatal(e)
	}
	return d
}

type testNotice struct{ calls int }

func (n *testNotice) EnqueueFeeCount(_ context.Context, _ pgx.Tx, _ value.ID, _ value.Date, count int32) error {
	n.calls++
	if count != 1 || n.calls == 1 {
		return a.FeeDependency
	}
	return nil
}
func TestFeeReminderRetry(t *testing.T) {
	f := newFees(t)
	f.bill(t)
	n := &testNotice{}
	day := dateForFees(t, "2026-12-16")
	e := f.repo.RemindOn(f.ctx, f.maker.Staff, day, n)
	if !errors.Is(e, a.FeeDependency) {
		t.Fatal(e)
	}
	for range 2 {
		if e = f.repo.RemindOn(f.ctx, f.maker.Staff, day, n); e != nil {
			t.Fatal(e)
		}
	}
	if n.calls != 2 {
		t.Fatal(n.calls)
	}
}
