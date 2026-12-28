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

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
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

// FR-017: a reminder that could not be queued claims nothing, the next sweep
// sends it once, and a unit with fees off or a lapsed subscription gets none.
func TestFeeReminderSweep(t *testing.T) {
	f := newFees(t)
	f.bill(t)
	scope, _ := tenancy.From(f.ctx)
	worker, e := db.OpenPool(t.Context(), f.workerURL, "finance", 2)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(worker.Close)
	flags, ent := false, reminderEntitlement{err: entitlement.ErrModuleReadOnly}
	sweep := func(day int) error {
		clock := value.FixedClock{T: time.Date(2026, 12, day, 2, 0, 0, 0, time.UTC)}
		return pgfees.NewSavingsRepository(worker, clock).SweepFeeReminders(t.Context(), pgfees.FeeReminders{Entitlement: &ent,
			Enabled:    func(_ context.Context, unit value.ID) (bool, error) { return flags && unit == scope.Unit, nil },
			Treasurers: func(context.Context) ([]value.ID, error) { return []value.ID{f.maker.Staff}, nil }})
	}
	sent := func(want int) {
		t.Helper()
		var claims, events int
		if e := f.owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM finance.fee_reminder),
 (SELECT count(*) FROM finance.outbox WHERE name='finance.fees_overdue' AND payload->>'holder_staff_id'=$1 AND payload->>'invoice_count'='1')`, f.maker.Staff.String()).Scan(&claims, &events); e != nil || claims != want || events != want {
			t.Fatalf("%d claims and %d events, want %d: %v", claims, events, want, e)
		}
	}
	run := func(day, want int) {
		t.Helper()
		if e := sweep(day); e != nil {
			t.Fatal(e)
		}
		sent(want)
	}
	run(16, 0) // Fees are off.
	flags = true
	run(16, 0) // The subscription lapsed.
	ent.err = nil
	if _, e := f.owner.Exec(t.Context(), "ALTER TABLE finance.outbox ADD CONSTRAINT refuse CHECK (name<>'finance.fees_overdue')"); e != nil {
		t.Fatal(e)
	}
	if sweep(16) == nil {
		t.Fatal("a refused event went unnoticed")
	}
	sent(0)
	if _, e := f.owner.Exec(t.Context(), "ALTER TABLE finance.outbox DROP CONSTRAINT refuse"); e != nil {
		t.Fatal(e)
	}
	run(16, 1)
	run(16, 1)
	run(17, 1) // Nothing new became overdue.
}

type reminderEntitlement struct {
	entitlement.Service
	err error
}

func (r *reminderEntitlement) Check(context.Context, string, bool) error { return r.err }

// Only an unpaid bill grows old: a paid one and a gift do not, and the guardian reads the same (0019 AC-016 and AC-017).
func TestFeeOverdueForTheSchoolAndTheGuardian(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.repo.Desk = testCounter{}
	basis := f.repo.Basis.(feeBasis)
	basis.rule.AcceptVoluntary = true
	f.repo.Basis = basis
	december := f.bill(t).InvoiceIDs[0]
	november := f.novemberBill(t, f.student)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(november, 150_003), nil, nil)
	f.call(t, f.maker, "recordFeeContribution", value.ID{}, 0, a.FeeContributionCreate{Channel: "cash", Amount: 20_000, ReceivedOn: "2026-12-10"}, nil, nil)
	later := f.on(17)
	c := later.maker
	c.Read = true
	var aging a.FeeAging
	later.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{AsOf: "2026-12-17"}, &aging, nil)
	for _, b := range aging.Buckets {
		if b.Bucket == "days_1_30" && (b.InvoiceCount != 1 || b.Amount != 150_003) || b.Bucket != "days_1_30" && b.Amount != 0 {
			t.Errorf("%s holds %d bills of %d", b.Bucket, b.InvoiceCount, b.Amount)
		}
	}
	parent := value.NewID()
	later.repo.Links = verifiedFamily{parent: {f.student: "Murid Uji"}}
	raw, e := later.repo.ExecuteFee(later.ctx, a.FeeCommand{Operation: "listGuardianFeeInvoices", Permission: "finance.guardian_fee_invoice.read", Subject: parent, Read: true, Input: a.GuardianFeeQuery{Limit: 20}})
	var list a.GuardianInvoicePage
	if e != nil || json.Unmarshal(raw, &list) != nil || len(list.Items) != 2 {
		t.Fatalf("the guardian reads %d bills: %v", len(list.Items), e)
	}
	for _, i := range list.Items {
		if late := i.ID == december; i.ReminderDue != late || late && i.OverdueDays != 2 || !late && i.Status != "paid" {
			t.Errorf("%s: %s, %d days late, reminder %v", i.Occurrence, i.Status, i.OverdueDays, i.ReminderDue)
		}
	}
}
