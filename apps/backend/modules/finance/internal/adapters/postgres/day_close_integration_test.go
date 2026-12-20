//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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
	today := value.Today(&stepClock{now: at("2027-01-13", 14)})
	x, _ := dayCloseFixture(t, at("2027-01-13", 14))
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: today, Counts: closeCounts(0)})
	locked := x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version})
	if len(locked.Custody) != 1 || locked.Custody[0].Staff != x.holder.Staff || locked.Custody[0].Amount != 15000 {
		t.Fatalf("custody at lock %+v", locked.Custody)
	}
	got, err := x.store.DayCloses(x.ctx, application.DayCloseFilter{ID: d.ID, Limit: 1})
	if err != nil || len(got) != 1 || len(got[0].Custody) != 1 || got[0].Report != "BA/1" {
		t.Fatalf("stored close %+v %v", got, err)
	}
}

// AC-031: a day close waits for the handovers of its date and for earlier days with postings.
func TestDayCloseRefusals(t *testing.T) {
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
	x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "k6", ID: thu.ID, Version: thu.Version})
	fri := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "k7", Date: friday, Counts: counts})
	if fri.Opening != 15000 || fri.Expected != 15000 {
		t.Fatalf("Friday opens with Thursday's counted cash: %+v", fri)
	}
}

// AC-028: a deposit racing the lock is dated on the open day and refuses the lock, or lands after it.
func TestDayCloseLockRacesDeposit(t *testing.T) {
	for run := range 8 {
		t.Run(fmt.Sprint(run), func(t *testing.T) {
			friday := value.Today(&stepClock{now: at("2027-01-15", 14)})
			x, _ := dayCloseFixture(t, at("2027-01-15", 14))
			d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: friday, Counts: closeCounts(0)})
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
