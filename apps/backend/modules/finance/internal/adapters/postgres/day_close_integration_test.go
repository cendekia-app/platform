//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type stepClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *stepClock) set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

// at returns a moment of a Jakarta day.
func at(day string, hour int) time.Time {
	t, err := time.ParseInLocation("2006-01-02", day, time.FixedZone("WIB", 7*3600))
	if err != nil {
		panic(err)
	}
	return t.Add(time.Duration(hour) * time.Hour)
}

type seqNumbers struct {
	mu sync.Mutex
	n  int
}

func (s *seqNumbers) NextNumber(_ context.Context, _ pgx.Tx, _ string, _ value.Date) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	return fmt.Sprintf("BA/%d", s.n), nil
}

func closeCounts(amount value.Rupiah) []domain.DenominationCount {
	return []domain.DenominationCount{{Denomination: domain.Denomination{Value: 1000, Form: "note"}, Quantity: int32(amount / 1000)}}
}

func (x cashFixture) dayClose(t *testing.T, c application.DayCloseCommand) domain.DayClose {
	t.Helper()
	d, _, err := x.store.ChangeDayClose(x.ctx, x.counter, c)
	if err != nil {
		t.Fatalf("%s: %v", c.Action, err)
	}
	return d
}

func dayCloseFixture(t *testing.T, now time.Time) (cashFixture, *stepClock) {
	t.Helper()
	clock := &stepClock{now: now}
	x := cashSetupClock(t, clock)
	x.store.Numbers = &seqNumbers{}
	return x, clock
}

func (x cashFixture) closeHandover(t *testing.T, key string) {
	t.Helper()
	h, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "create-" + key, Cash: x.cash})
	if err != nil {
		t.Fatal(err)
	}
	if h, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "count-" + key, ID: h.ID, Version: h.Version, Amount: h.Expected}); err != nil || h.State != "closed" {
		t.Fatalf("close handover %+v %v", h, err)
	}
}

// AC-029, AC-032, AC-033, AC-034, AC-046 and AC-027: count, recount, lock with a shortage, then post on the next school day.
func TestDayCloseCountsRecountsLocks(t *testing.T) {
	t.Parallel()
	friday := value.Today(&stepClock{now: at("2027-01-15", 14)})
	x, _ := dayCloseFixture(t, at("2027-01-15", 14))
	x.closeHandover(t, "friday")

	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: friday, Counts: closeCounts(10000), Counted: 10000})
	if d.Status != "counted" || d.Opening != 0 || d.Expected != 15000 || d.Counted != 10000 || d.Difference() != -5000 || d.Attempts != 1 {
		t.Fatalf("count %+v", d)
	}
	if len(d.Lines) != 1 || d.Lines[0] != (domain.CloseLine{Kind: "handover_in", Amount: 15000, Count: 1}) {
		t.Fatalf("lines %+v", d.Lines)
	}
	if d.Opening+d.Lines[0].Amount != d.Expected {
		t.Fatal("opening and movements do not reach the expected amount")
	}

	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount-1", ID: d.ID, Version: d.Version, Counts: closeCounts(15000), Counted: 15000})
	if d.Attempts != 2 || d.Difference() != 0 {
		t.Fatalf("recount %+v", d)
	}
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount-2", ID: d.ID, Version: d.Version, Counts: closeCounts(10000), Counted: 10000})
	rows, readErr := x.store.DayCloses(x.ctx, application.DayCloseFilter{ID: d.ID, Limit: 1})
	if readErr != nil || len(rows) != 1 || len(rows[0].Recounters) != 1 || rows[0].Recounters[0] != x.counter.Staff {
		t.Fatalf("stored recounters %+v %v", rows, readErr)
	}
	var attempts int
	if err := x.owner.QueryRow(x.ctx, `SELECT count(*) FROM finance.day_close_count`).Scan(&attempts); err != nil || attempts != 3 || d.Attempts != 3 {
		t.Fatalf("attempts %d %d %v", attempts, d.Attempts, err)
	}

	lock := application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version}
	if _, _, err := x.store.ChangeDayClose(x.ctx, x.counter, lock); !errors.Is(err, domain.ErrNoteRequired) {
		t.Fatalf("lock without a note: %v", err)
	}
	lock.Note = "Uang kembalian hilang"
	locked := x.dayClose(t, lock)
	report, reportErr := x.store.Repo.ReportClose(x.ctx, friday.AddDays(1), value.ID{})
	if reportErr != nil || report.Date != friday || report.Safe != 10000 || report.Receivable != 5000 || report.Counted-report.Expected != -5000 || report.Difference != 0 {
		t.Fatalf("latest locked report: %+v %v", report, reportErr)
	}
	if locked.Status != "locked" || locked.Report != "BA/1" || locked.LockedBy != x.counter.Staff {
		t.Fatalf("lock %+v", locked)
	}
	var shortage, safe value.Rupiah
	var events int
	if err := x.owner.QueryRow(x.ctx, `SELECT (SELECT balance FROM finance.ledger_account WHERE kind='staff_receivable' AND holder_id=$1),
 (SELECT balance FROM finance.ledger_account WHERE kind='custody_cash' AND holder_kind='safe'),
 (SELECT count(*) FROM finance.outbox WHERE name='finance.day_closed')`, x.counter.Staff).Scan(&shortage, &safe, &events); err != nil || shortage != 5000 || safe != 10000 || events != 1 {
		t.Fatalf("shortage %d safe %d events %d %v", shortage, safe, events, err)
	}
	if _, _, err := x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "create", Key: "again", Date: friday, Counts: closeCounts(0)}); !errors.Is(err, domain.ErrDayClosed) {
		t.Fatalf("a locked day: %v", err)
	}

	day, err := x.store.BusinessDay(x.ctx)
	if err != nil || !day.TodayLocked || day.Today != friday || day.Posting != friday.AddDays(1) {
		t.Fatalf("business day %+v %v", day, err)
	}
	x.deposit(t, "after-lock", 1000)
	var posted value.Date
	if err = x.owner.QueryRow(x.ctx, `SELECT max(posted_on) FROM finance.ledger_journal WHERE source='finance.collective_deposit'`).Scan(&posted); err != nil || posted != friday.AddDays(1) {
		t.Fatalf("deposit dated %s, want %s: %v", posted, friday.AddDays(1), err)
	}
	for _, table := range []string{"day_close", "day_close_count"} {
		t.Run(table, func(t *testing.T) { assertCashIsolation(t, x, table) })
	}
}

// AC-034: custody still held at lock is recorded with the close.
func TestDayCloseRecordsStaffCustody(t *testing.T) {
	t.Parallel()
	today := value.Today(&stepClock{now: at("2027-01-13", 14)})
	x, _ := dayCloseFixture(t, at("2027-01-13", 14))
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: today, Counts: closeCounts(0)})
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(0)})
	locked := x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version})
	if len(locked.Custody) != 1 || locked.Custody[0].Staff != x.holder.Staff || locked.Custody[0].Amount != 15000 {
		t.Fatalf("custody at lock %+v", locked.Custody)
	}
	got, err := x.store.DayCloses(x.ctx, application.DayCloseFilter{ID: d.ID, Limit: 1})
	if err != nil || len(got) != 1 || len(got[0].Recounters) != 1 || len(got[0].Custody) != 1 || got[0].Report != "BA/1" {
		t.Fatalf("stored close %+v %v", got, err)
	}
}

// AC-031: a day close waits for the handovers of its date and for earlier days with postings.
func TestDayCloseRefusals(t *testing.T) {
	t.Parallel()
	thursday := value.Today(&stepClock{now: at("2027-01-14", 14)})
	x, clock := dayCloseFixture(t, at("2027-01-14", 14))
	counts := closeCounts(0)

	h, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "open", Cash: x.cash})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "create", Key: "k1", Date: thursday, Counts: counts}); !errors.Is(err, domain.ErrHandoversPending) {
		t.Fatalf("open handover: %v", err)
	}
	if h, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "short", ID: h.ID, Version: h.Version, Amount: 1000}); err != nil || h.State != "disputed" {
		t.Fatalf("dispute %+v %v", h, err)
	}
	if _, _, err = x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "create", Key: "k2", Date: thursday, Counts: counts}); !errors.Is(err, domain.ErrHandoversPending) {
		t.Fatalf("disputed handover: %v", err)
	}
	if _, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "match", ID: h.ID, Version: h.Version, Amount: h.Expected}); err != nil {
		t.Fatal(err)
	}

	clock.set(at("2027-01-15", 14))
	friday := value.Today(clock)
	var order postgres.DayCloseOrderError
	if _, _, err = x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "create", Key: "k3", Date: friday, Counts: counts}); !errors.As(err, &order) || order.Date != thursday || !errors.Is(err, domain.ErrDayOrder) {
		t.Fatalf("earlier day unlocked: %v", err)
	}
	if _, _, err = x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "create", Key: "k4", Date: friday.AddDays(1), Counts: counts}); !errors.Is(err, domain.ErrDayFuture) {
		t.Fatalf("future day: %v", err)
	}
	day, err := x.store.BusinessDay(x.ctx)
	if err != nil || day.TodayLocked || day.OldestUnlocked == nil || *day.OldestUnlocked != thursday {
		t.Fatalf("business day %+v %v", day, err)
	}

	thu := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "k5", Date: thursday, Counts: closeCounts(15000), Counted: 15000})
	thu = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "k5-recount", ID: thu.ID, Version: thu.Version, Counts: closeCounts(15000), Counted: 15000})
	x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "k6", ID: thu.ID, Version: thu.Version})
	fri := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "k7", Date: friday, Counts: counts})
	if fri.Opening != 15000 || fri.Expected != 15000 {
		t.Fatalf("Friday opens with Thursday's counted cash: %+v", fri)
	}
}

// AC-028: a deposit racing the lock is dated on the open day and refuses the lock, or lands after it.
func TestDayCloseLockRacesDeposit(t *testing.T) {
	t.Parallel()
	for run := range 8 {
		t.Run(fmt.Sprint(run), func(t *testing.T) {
			friday := value.Today(&stepClock{now: at("2027-01-15", 14)})
			x, _ := dayCloseFixture(t, at("2027-01-15", 14))
			d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: friday, Counts: closeCounts(0)})
			d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(0)})
			var wg sync.WaitGroup
			var lockErr, depositErr error
			wg.Go(func() {
				_, _, lockErr = x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version})
			})
			wg.Go(func() {
				dep := domain.Submission{CollectiveDeposit: deposit("racing", []value.ID{x.account}), Class: x.class}
				_, depositErr = x.pending.Submit(x.ctx, dep)
			})
			wg.Wait()
			if depositErr != nil {
				t.Fatalf("deposit: %v", depositErr)
			}
			var latest value.Date
			if err := x.owner.QueryRow(x.ctx, `SELECT max(posted_on) FROM finance.ledger_journal WHERE source='finance.collective_deposit'`).Scan(&latest); err != nil {
				t.Fatal(err)
			}
			switch {
			case lockErr == nil && latest != friday.AddDays(1):
				t.Fatalf("lock won but the deposit is dated %s", latest)
			case lockErr != nil && (!errors.Is(lockErr, domain.ErrStaleVersion) || latest != friday):
				t.Fatalf("deposit won: lock %v, deposit dated %s", lockErr, latest)
			}
			var onLocked int
			if err := x.owner.QueryRow(x.ctx, `SELECT count(*) FROM finance.ledger_journal j, finance.ledger_period p
 WHERE p.locked_through IS NOT NULL AND j.posted_on <= p.locked_through AND j.source='finance.collective_deposit' AND j.recorded_at > (SELECT coalesce(max(locked_at),'-infinity') FROM finance.day_close)`).Scan(&onLocked); err != nil || onLocked != 0 {
				t.Fatalf("%d journals dated on a locked day after the lock: %v", onLocked, err)
			}
		})
	}
}

// Reads answer only while finance.day_close is on.
func TestDayCloseReadsNeedTheFlag(t *testing.T) {
	t.Parallel()
	x, _ := dayCloseFixture(t, at("2027-01-13", 14))
	off := x.store
	off.Flags = cashFlags{}
	if _, err := off.DayCloses(x.ctx, application.DayCloseFilter{Limit: 1}); !errors.Is(err, domain.ErrCustodyDisabled) {
		t.Fatalf("list with the flag off: %v", err)
	}
	if _, err := off.BusinessDay(x.ctx); !errors.Is(err, domain.ErrCustodyDisabled) {
		t.Fatalf("business day with the flag off: %v", err)
	}
	if _, err := x.store.BusinessDay(x.ctx); err != nil {
		t.Fatalf("business day with the flag on: %v", err)
	}
}

// Another unit cannot read, insert into or change a day close, and a count can never be edited or removed.
func TestDayCloseTenantIsolation(t *testing.T) {
	t.Parallel()
	today := value.Today(&stepClock{now: at("2027-01-13", 14)})
	x, _ := dayCloseFixture(t, at("2027-01-13", 14))
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: today, Counts: closeCounts(0)})
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(0)})
	x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version})

	other := value.NewID()
	clearFixture(t, x.owner, other, x.store.Repo)
	foreign := tenancy.With(x.ctx, tenancy.Scope{Unit: other, Write: true})
	if rows, err := x.store.DayCloses(foreign, application.DayCloseFilter{Limit: 5}); err != nil || len(rows) != 0 {
		t.Fatalf("another unit reads %d day closes: %v", len(rows), err)
	}
	if _, _, err := x.store.ChangeDayClose(foreign, x.counter, application.DayCloseCommand{Action: "recount", Key: "other", ID: d.ID, Version: d.Version, Counts: closeCounts(0)}); !errors.Is(err, domain.ErrCashMissing) {
		t.Fatalf("another unit recounts: %v", err)
	}

	scope, _ := tenancy.From(x.ctx)
	tx, err := x.owner.Begin(x.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(x.ctx) }()
	if _, err = tx.Exec(x.ctx, "SET LOCAL ROLE cendekia_app"); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(x.ctx, `SELECT set_config('app.unit_id',$1,true)`, value.NewID().String()); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"day_close", "day_close_count"} {
		var n int
		if err = tx.QueryRow(x.ctx, "SELECT count(*) FROM finance."+table).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: another unit sees %d rows: %v", table, n, err)
		}
	}
	tag, err := tx.Exec(x.ctx, `UPDATE finance.day_close SET note='x'`)
	if err != nil || tag.RowsAffected() != 0 {
		t.Fatalf("another unit updates %d day closes: %v", tag.RowsAffected(), err)
	}
	requireDenied(t, x.ctx, tx, `INSERT INTO finance.day_close(unit_id,id,business_date,opening_amount,expected_amount,counted_amount,journal_mark,created_by) VALUES ($1,$2,$3,0,0,0,0,$2)`, scope.Unit, value.NewID(), today)
	requireDenied(t, x.ctx, tx, `INSERT INTO finance.day_close_count(unit_id,id,day_close_id,attempt,denominations,counted_amount,counted_by,counted_at) VALUES ($1,$2,$3,2,'[]',0,$2,now())`, scope.Unit, value.NewID(), d.ID)
	requireDenied(t, x.ctx, tx, `UPDATE finance.day_close_count SET counted_amount=1 WHERE day_close_id=$1`, d.ID)
	_ = tx.Rollback(x.ctx)

	for _, statement := range []string{`UPDATE finance.day_close_count SET counted_amount=1`, `DELETE FROM finance.day_close_count`, `TRUNCATE finance.day_close_count`} {
		if _, err = x.owner.Exec(x.ctx, statement); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

// A handover correction moves cash between custody and clearing only; the day still counts and locks.
func TestDayCloseAfterHandoverCorrection(t *testing.T) {
	t.Parallel()
	today := value.Today(&stepClock{now: at("2027-01-13", 14)})
	x, _ := dayCloseFixture(t, at("2027-01-13", 14))
	h := x.submit(t)
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "short", ID: h.ID, Amount: 5000, Version: h.Version})
	if err != nil || h.State != "disputed" {
		t.Fatalf("count %+v %v", h, err)
	}
	if h, _, err = x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "correct", Key: "fix", ID: h.ID, Line: x.line, Amount: 5000, Note: "Jumlah keliru", Version: h.Version}); err != nil || h.State != "closed" {
		t.Fatalf("correct %+v %v", h, err)
	}
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: today, Counts: closeCounts(5000), Counted: 5000})
	if d.Expected != 5000 || len(d.Lines) != 1 || d.Lines[0].Kind != "handover_in" || d.Lines[0].Amount != 5000 {
		t.Fatalf("day close %+v", d)
	}
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(5000), Counted: 5000})
	if locked := x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version}); locked.Status != "locked" {
		t.Fatalf("lock %+v", locked)
	}
}

// BR-011: an approved correction of a credited deposit moves the safe, so the day shows it, counts and locks.
func TestDayCloseAfterCreditedCorrection(t *testing.T) {
	t.Parallel()
	today := value.Today(&stepClock{now: at("2027-01-13", 14)})
	for name, tc := range map[string]struct {
		amount, expected value.Rupiah
		line             domain.CloseLine
	}{
		"lower":  {9000, 9000, domain.CloseLine{Kind: "deposit_correction_out", Amount: 6000, Count: 1}},
		"higher": {20000, 20000, domain.CloseLine{Kind: "deposit_correction_in", Amount: 5000, Count: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			x, _ := dayCloseFixture(t, at("2027-01-13", 14))
			x.store.Settings = &depositCap{limit: 100_000_000}
			x.closeHandover(t, name)
			scope := access.Filter{All: true}
			r, err := x.store.ChangeCorrection(x.ctx, x.holder, application.CorrectionCommand{Key: "new", Action: "create", Line: x.line, Amount: &tc.amount, Decision: application.Decision{Reason: "Salah jumlah setoran"}, Scope: scope})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = x.store.ChangeCorrection(x.ctx, x.counter, application.CorrectionCommand{Key: "approve", Action: "approve", Decision: application.Decision{ID: r.ID, Version: r.Version}, Scope: scope}); err != nil {
				t.Fatal(err)
			}
			counts := closeCounts(tc.expected)
			d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: today, Counts: counts, Counted: tc.expected})
			want := []domain.CloseLine{{Kind: "handover_in", Amount: 15000, Count: 1}, tc.line}
			if d.Expected != tc.expected || d.Difference() != 0 || len(d.Lines) != 2 || !slices.Contains(d.Lines, want[0]) || !slices.Contains(d.Lines, want[1]) {
				t.Fatalf("day close %+v", d)
			}
			d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: counts, Counted: tc.expected})
			if locked := x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version}); locked.Status != "locked" {
				t.Fatalf("lock %+v", locked)
			}
		})
	}
}

type probeNumbers struct {
	t        *testing.T
	sawJoint int
}

func (p *probeNumbers) NextNumber(ctx context.Context, tx pgx.Tx, _ string, _ value.Date) (string, error) {
	// The difference journal is posted earlier in the locking transaction: only that transaction can see it.
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM finance.ledger_journal WHERE source='finance.day_close_difference'`).Scan(&p.sawJoint); err != nil {
		p.t.Fatal(err)
	}
	return "BA/1", nil
}

// AC-035: the report number is taken inside the locking transaction, so a lock that fails afterwards gives
// it back (setting.NextNumber rolls back with its transaction, #830) and leaves nothing behind.
func TestDayCloseNumberIsTakenInTheLockTransaction(t *testing.T) {
	t.Parallel()
	today := value.Today(&stepClock{now: at("2027-01-13", 14)})
	x, _ := dayCloseFixture(t, at("2027-01-13", 14))
	x.closeHandover(t, "one")
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: today, Counts: closeCounts(10000), Counted: 10000})
	probe := &probeNumbers{t: t}
	failing := x.store
	failing.Numbers = probe
	failing.Audit = cashAudit{err: errors.New("audit down")}
	lock := application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version, Note: "Uang kembalian hilang"}
	if _, _, err := failing.ChangeDayClose(x.ctx, x.counter, lock); err == nil {
		t.Fatal("lock succeeded with the audit log down")
	}
	if probe.sawJoint != 1 {
		t.Fatalf("the number was not taken in the locking transaction (saw %d difference journals)", probe.sawJoint)
	}
	var counted bool
	if err := x.owner.QueryRow(x.ctx, `SELECT (SELECT status='counted' AND report_number IS NULL FROM finance.day_close)
 AND (SELECT count(*)=0 FROM finance.ledger_journal WHERE source='finance.day_close_difference')`).Scan(&counted); err != nil || !counted {
		t.Fatalf("a failed lock left state behind: %v %v", counted, err)
	}
	if locked := x.dayClose(t, lock); locked.Status != "locked" {
		t.Fatalf("retry %+v", locked)
	}
}

func requireDenied(t *testing.T, ctx context.Context, tx pgx.Tx, query string, args ...any) {
	t.Helper()
	err := pgx.BeginFunc(ctx, tx, func(inner pgx.Tx) error {
		_, err := inner.Exec(ctx, query, args...)
		return err
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("expected insufficient privilege for %s, got %v", query, err)
	}
}

func TestHandoverLateCount(t *testing.T) {
	t.Parallel()
	for _, locked := range []bool{false, true} {
		t.Run(fmt.Sprintf("locked=%t", locked), func(t *testing.T) {
			x, clock := dayCloseFixture(t, at("2027-01-14", 14))
			h := x.submit(t)

			on, memo := h.On, ""
			if locked {
				if _, err := x.owner.Exec(x.ctx, "UPDATE finance.ledger_period SET locked_through=$1", h.On); err != nil {
					t.Fatal(err)
				}
				on, memo = h.On.AddDays(1), "handover business date "+h.On.String()
			}
			clock.set(at("2027-01-15", 14))
			if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "late", ID: h.ID, Version: h.Version, Amount: h.Expected}); err != nil {
				t.Fatal(err)
			}

			var exact bool
			if err := x.owner.QueryRow(x.ctx, `SELECT count(*)=3
 AND count(*) FILTER(WHERE source='finance.collective_deposit' AND posted_on=$1)=1
 AND count(*) FILTER(WHERE source='finance.handover' AND source_ref=$2 AND posted_on=$3 AND coalesce(memo,'')=$4)=1
 AND count(*) FILTER(WHERE source='finance.deposit_credit' AND source_ref=$5 AND posted_on=$3 AND coalesce(memo,'')=$4)=1
 FROM finance.ledger_journal`, h.On, h.ID, on, memo, x.line).Scan(&exact); err != nil || !exact {
				t.Fatalf("unexpected journals: %v", err)
			}
		})
	}
}

func TestHandoverConcurrentClose(t *testing.T) {
	t.Parallel()
	for _, freeze := range []bool{false, true} {
		t.Run(fmt.Sprintf("freeze=%t", freeze), func(t *testing.T) {
			x, clock := dayCloseFixture(t, at("2027-01-14", 14))
			d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: value.Today(clock), Counts: closeCounts(0)})
			d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(0)})
			h := x.submit(t)
			tx, err := x.owner.Begin(x.ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(x.ctx) }()
			if freeze {
				if _, err = tx.Exec(x.ctx, `UPDATE finance.savings_account SET status='frozen', frozen_reason='Periksa kembali' WHERE id=$1`, x.account); err != nil {
					t.Fatal(err)
				}
			}
			result := make(chan error, 1)
			go func() {
				_, _, e := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "count", ID: h.ID, Version: h.Version, Amount: h.Expected})
				result <- e
			}()
			if freeze {
				if err = tx.Commit(x.ctx); err != nil {
					t.Fatal(err)
				}
				if err = <-result; err != nil {
					t.Fatalf("count during freeze: %v", err)
				}
				var credited bool
				if err := x.owner.QueryRow(x.ctx, `SELECT a.status='frozen' AND b.balance=$2
 FROM finance.savings_account a JOIN finance.ledger_account b ON b.id=a.ledger_account_id WHERE a.id=$1`, x.account, h.Expected).Scan(&credited); err != nil || !credited {
					t.Fatalf("expected frozen account with full credit: %v", err)
				}
				x.conserved(t, "concurrent freeze")
				return
			}
			_, _, err = x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version})
			if e := <-result; e != nil {
				t.Fatal(e)
			}
			if !errors.Is(err, domain.ErrHandoversPending) && !errors.Is(err, domain.ErrStaleVersion) {
				t.Fatalf("lock during count: %v", err)
			}
		})
	}
}

// AC-014: an open handover contributes a late signal without copying a staff name.
func TestWeeklyReportSnapshot(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-15", 14))
	x.submit(t)
	friday := value.Today(clock)
	if err := x.store.Repo.Snapshot(x.ctx, friday.AddDays(-4)); err != nil {
		t.Fatal(err)
	}
	var anonymous bool
	if err := x.owner.QueryRow(x.ctx, `SELECT count(*) > 0 AND bool_and(signal ? 'Staff' AND NOT (signal ?| ARRAY['Name','name','staffName']))
 FROM finance.weekly_report w CROSS JOIN LATERAL jsonb_array_elements(w.staff) signal`).Scan(&anonymous); err != nil || !anonymous {
		t.Errorf("expected populated weekly signals without names: %v", err)
	}
	for _, stmt := range []string{"UPDATE finance.weekly_report SET staff=staff", "DELETE FROM finance.weekly_report", "TRUNCATE finance.weekly_report"} {
		var pgErr *pgconn.PgError
		if _, err := x.owner.Exec(x.ctx, stmt); !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("owner %s: %v", stmt, err)
		}
	}
}

func TestDayCloseBlindLockHidesZeroDifference(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		counted value.Rupiah
	}{
		{"zero_diff", 15000},
		{"nonzero_diff", 10000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			today := value.Today(&stepClock{now: at("2027-01-15", 14)})
			x, _ := dayCloseFixture(t, at("2027-01-15", 14))
			x.closeHandover(t, "blind-lock")
			d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "create", Date: today, Counts: closeCounts(tc.counted), Counted: tc.counted})

			for _, note := range []string{"", "kurang"} {
				_, _, err := x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "lock", Key: "lock-" + note, ID: d.ID, Version: d.Version, Note: note})
				if !errors.Is(err, domain.ErrNoteRequired) {
					t.Fatalf("blind lock with note=%q returned %v, want %v", note, err, domain.ErrNoteRequired)
				}
			}

			// First treasurer recounts and unlocks their view; a second treasurer who has not recounted is still blocked without a note.
			d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(tc.counted), Counted: tc.counted})
			other := domain.CashActor{Staff: value.NewID(), Treasurer: true}
			if _, _, err := x.store.ChangeDayClose(x.ctx, other, application.DayCloseCommand{Action: "lock", Key: "other-lock", ID: d.ID, Version: d.Version}); !errors.Is(err, domain.ErrNoteRequired) {
				t.Fatalf("other blind treasurer lock returned %v, want %v", err, domain.ErrNoteRequired)
			}

			lock := application.DayCloseCommand{Action: "lock", Key: "final-lock", ID: d.ID, Version: d.Version}
			if tc.counted != 15000 {
				if _, _, err := x.store.ChangeDayClose(x.ctx, x.counter, lock); !errors.Is(err, domain.ErrNoteRequired) {
					t.Fatalf("nonzero diff lock without note returned %v", err)
				}
				lock.Note = "Selisih uang sudah diperiksa"
			}
			locked := x.dayClose(t, lock)
			if locked.Status != "locked" {
				t.Fatalf("expected locked, got %+v", locked)
			}
		})
	}
}

func TestPostingRequiresWeekOfLockedDay(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-15", 14))
	friday := value.Today(clock)
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: friday, Counts: closeCounts(0)})
	x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version, Note: "Dikunci tanpa hitung ulang"})
	submission := domain.Submission{CollectiveDeposit: deposit("after-lock", []value.ID{x.account}), Class: x.class}
	submission.Lines[0].Amount = 1000
	unavailable := errors.New("calendar unavailable")
	x.store.Repo.Week = func(context.Context, value.Date) ([]int32, error) { return nil, unavailable }
	if _, err := x.pending.Submit(x.ctx, submission); !errors.Is(err, unavailable) {
		t.Fatalf("calendar failure: %v", err)
	}
	x.store.Repo.Week = func(_ context.Context, on value.Date) ([]int32, error) {
		if on != friday {
			t.Fatalf("week on %v, want %v", on, friday)
		}
		return []int32{1, 2, 3, 4, 5}, nil
	}
	if result, err := x.pending.Submit(x.ctx, submission); err != nil || result.On != friday.AddDays(3) || result.Replayed {
		t.Fatalf("retry on Monday: %v %v", result.On, err)
	}
}
