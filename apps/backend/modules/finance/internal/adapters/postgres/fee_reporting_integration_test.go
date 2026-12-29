//go:build integration

package postgres_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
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

// Once the day is closed, bills and payments carry the next school day's date. The reports a treasurer opens that evening, or
// during the weekend that follows, hold them and name that day (0019 AC-016).
func TestFeeReportsAfterTheDayClosed(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	principal := a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}
	f.repo.Desk = office{teller: f.maker.Staff, principal: principal.Staff}
	f.repo.Week = func(context.Context, value.Date) ([]int32, error) { return []int32{1, 2, 3, 4, 5}, nil }
	day := func(n int) *feeFixture {
		on := f.on(n)
		on.repo.Week = f.repo.Week
		return on
	}
	december := f.bill(t).InvoiceIDs[0]
	scope, _ := tenancy.From(f.ctx)
	lock := func(on string) {
		t.Helper()
		if _, e := f.owner.Exec(t.Context(), `INSERT INTO finance.ledger_period(unit_id,locked_through) VALUES($1,$2::date) ON CONFLICT(unit_id) DO UPDATE SET locked_through=EXCLUDED.locked_through`, scope.Unit, on); e != nil {
			t.Fatal(e)
		}
	}
	pay := func(on *feeFixture, received string, invoice value.ID, n value.Rupiah) {
		t.Helper()
		in := cashPayment(invoice, n)
		in.ReceivedOn = received
		on.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, nil)
	}
	c := f.checker
	c.Read = true
	aging := func(on *feeFixture, asOf string) (out a.FeeAging) {
		t.Helper()
		on.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{AsOf: asOf}, &out, nil)
		return out
	}
	month := func(on *feeFixture, m string) (out a.FeeMonthlySummary) {
		t.Helper()
		on.call(t, c, "getFeeMonthlySummary", value.ID{}, 0, a.FeeMonthlySummaryQuery{Month: m}, &out, nil)
		return out
	}
	friday := day(11)
	lock("2026-12-11")
	if got := aging(friday, ""); got.AsOf != "2026-12-11" || got.Total != 150_003 {
		t.Fatalf("nothing is recorded after the closed day: as of %s, %d", got.AsOf, got.Total)
	}
	november := friday.novemberBill(t, f.student)
	for _, now := range []*feeFixture{friday, day(12), day(13), day(14)} {
		got, sum := aging(now, ""), month(now, "2026-12")
		if got.AsOf != "2026-12-14" || got.Total != 300_006 || got.CurrentBills.InvoiceCount != 2 {
			t.Fatalf("arrears as of %s: %d in %d bills", got.AsOf, got.Total, got.CurrentBills.InvoiceCount)
		}
		if sum.ThroughOn != "2026-12-14" || sum.NewBillsNet != 300_006 || sum.ClosingReceivable != 300_006 || sum.Reconciliation != "matched" {
			t.Fatalf("month through %s: %+v", sum.ThroughOn, sum)
		}
	}
	if left := month(friday, "2026-12").UnclosedSchoolDays; slices.Contains(left, "2026-12-14") {
		t.Fatalf("a day that has not come is called open: %v", left)
	}
	// The closed day itself still reads as it was closed, and nobody reads further than the books go.
	if got := aging(friday, "2026-12-11"); got.Total != 150_003 {
		t.Fatalf("the closed day changed to %d", got.Total)
	}
	friday.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{AsOf: "2026-12-15"}, nil, a.FeeInvalid)

	// Cash another desk took for the next day stays hidden until somebody else counts it, through every way in.
	pay(friday, "2026-12-11", november, 50_000)
	for _, now := range []*feeFixture{friday, day(12)} {
		for _, asOf := range []string{"", "2026-12-14"} {
			now.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{AsOf: asOf}, nil, countPending)
		}
		now.call(t, c, "getFeeMonthlySummary", value.ID{}, 0, a.FeeMonthlySummaryQuery{Month: "2026-12"}, nil, countPending)
		for _, monthly := range []bool{false, true} {
			source := a.FeeExport{Monthly: monthly, Fees: &a.FeeAccess{Store: now.repo, Access: reportReader{staff: c.Staff}, Entitlement: &reminderEntitlement{}}}
			err := source.Rows(tenancy.WithSubject(f.ctx, c.Subject.String()), map[string]string{"month": "2026-12"}, func([]any) error { t.Fatal("export wrote a row"); return nil })
			if !errors.Is(err, countPending) {
				t.Fatal(err)
			}
		}
	}
	if got := aging(friday, "2026-12-11"); got.Total != 150_003 {
		t.Fatalf("the closed day shows %d while cash waits for its count", got.Total)
	}
	var h a.FeeHandover
	friday.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	friday.call(t, f.checker, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 50_000}, nil, nil)
	if got := aging(friday, ""); got.Total != 250_006 {
		t.Fatalf("after the count %d is unpaid", got.Total)
	}
	rows := 0
	source := a.FeeExport{Fees: &a.FeeAccess{Store: friday.repo, Access: reportReader{staff: c.Staff}, Entitlement: &reminderEntitlement{}}}
	if err := source.Rows(tenancy.WithSubject(f.ctx, c.Subject.String()), nil, func(row []any) error {
		rows++
		if row[0] != "2026-12-14" {
			t.Errorf("the export names %v", row[0])
		}
		return nil
	}); err != nil || rows != 15 {
		t.Fatalf("exported %d rows: %v", rows, err)
	}

	// A bill due on the day it is closed is not late that evening, though the books already reach the next day.
	tuesday := day(15)
	lock("2026-12-15")
	pay(tuesday, "2026-12-15", december, 1_000)
	tuesday.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	tuesday.call(t, f.checker, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 1_000}, nil, nil)
	for now, late := range map[int]int32{15: 0, 16: 2} {
		got := aging(day(now), "")
		if got.AsOf != "2026-12-16" || got.Total != 249_006 || got.Buckets[1].InvoiceCount != late {
			t.Fatalf("on the %dth, as of %s: %d unpaid, %d bills late", now, got.AsOf, got.Total, got.Buckets[1].InvoiceCount)
		}
	}

	// Closed on the last day of a month, the next month is already open to read.
	last := day(31)
	lock("2026-12-31")
	last.call(t, c, "getFeeMonthlySummary", value.ID{}, 0, a.FeeMonthlySummaryQuery{Month: "2027-01"}, nil, a.FeeInvalid)
	pay(last, "2026-12-31", december, 2_000)
	last.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	last.call(t, f.checker, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 2_000}, nil, nil)
	if got := month(last, "2026-12"); got.ThroughOn != "2026-12-31" || got.ClosingReceivable != 249_006 {
		t.Fatalf("December through %s closes at %d", got.ThroughOn, got.ClosingReceivable)
	}
	if got := month(last, "2027-01"); got.ThroughOn != "2027-01-01" || got.CollectionsTotal != 2_000 || got.Reconciliation != "matched" {
		t.Fatalf("January through %s: %+v", got.ThroughOn, got)
	}
}
