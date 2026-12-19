//go:build integration

package integration

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func approval() ledger.Approval {
	return ledger.Approval{CorrectionID: value.NewID(), RequestedBy: value.NewID(), ApprovedBy: value.NewID()}
}

func (l *ledgerDB) reverse(t *testing.T, unit value.ID, id ledger.JournalID, reason string, on value.Date, a ledger.Approval) (ledger.JournalID, error) {
	t.Helper()
	var r ledger.JournalID
	err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		r, err = l.book.Reverse(ctx, tx, id, reason, on, a)
		return err
	})
	return r, err
}

func (l *ledgerDB) lockThrough(t *testing.T, unit value.ID, day value.Date) error {
	t.Helper()
	return l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error { return l.book.LockThrough(ctx, tx, day) })
}

func (l *ledgerDB) openDay(t *testing.T, unit value.ID) value.Date {
	t.Helper()
	var d value.Date
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		d, err = l.book.OpenDay(ctx, tx)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return d
}

const reason = "Salah input nominal setoran"

// AC-007: an approved reversal negates the original on the open day.
func TestLedgerReverseNegatesOnOpenDay(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	yesterday := l.today.AddDays(-1)
	j := l.deposit(cash, student, 10_000)
	j.On = yesterday
	id, err := l.post(t, unit, j)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.lockThrough(t, unit, yesterday); err != nil {
		t.Fatal(err)
	}
	a := approval()
	rid, err := l.reverse(t, unit, id, reason, l.today, a)
	if err != nil {
		t.Fatal(err)
	}
	var r, orig ledger.JournalView
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		if r, err = l.book.Journal(ctx, tx, rid); err != nil {
			return err
		}
		orig, err = l.book.Journal(ctx, tx, id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if r.Source != ledger.SourceReversal || r.SourceRef != id || r.On != l.today || r.ReversalOf != id ||
		r.Reason != reason || r.Approval != a || r.RecordedBy != a.RequestedBy {
		t.Errorf("reversal view = %+v", r)
	}
	if orig.ReversedBy != rid {
		t.Errorf("original reversed by %s, want %s", orig.ReversedBy, rid)
	}
	for _, m := range r.Postings {
		if m.Change != -10_000 || m.BalanceAfter != 0 {
			t.Errorf("reversal movement on %s: change %d, after %d; want -10000 and 0", m.Account, m.Change, m.BalanceAfter)
		}
	}
	if got := l.account(t, unit, student).Balance; got != 0 {
		t.Errorf("student balance = %d, want 0", got)
	}
}

// AC-008: a self-approved or unexplained reversal is refused.
func TestLedgerReverseNeedsApproval(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	id, err := l.post(t, unit, l.deposit(cash, student, 10_000))
	if err != nil {
		t.Fatal(err)
	}
	self := approval()
	self.ApprovedBy = self.RequestedBy
	noApprover := approval()
	noApprover.ApprovedBy = value.ID{}
	for name, c := range map[string]struct {
		reason string
		a      ledger.Approval
	}{
		"self-approved":    {reason, self},
		"zero approver":    {reason, noApprover},
		"reason too short": {"salah", approval()},
	} {
		if _, err := l.reverse(t, unit, id, c.reason, l.today, c.a); !errors.Is(err, ledger.ErrInvalidApproval) {
			t.Errorf("%s: err = %v, want ErrInvalidApproval", name, err)
		}
	}
	if n := l.count(t, "ledger_journal"); n != 1 {
		t.Errorf("%d journals, want 1", n)
	}
}

// AC-009: a reversal cannot be repeated or reversed.
func TestLedgerReverseOnce(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	id, err := l.post(t, unit, l.deposit(cash, student, 10_000))
	if err != nil {
		t.Fatal(err)
	}
	rid, err := l.reverse(t, unit, id, reason, l.today, approval())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.reverse(t, unit, id, reason, l.today, approval()); !errors.Is(err, ledger.ErrAlreadyReversed) {
		t.Errorf("second reversal: err = %v, want ErrAlreadyReversed", err)
	}
	if _, err := l.reverse(t, unit, rid, reason, l.today, approval()); !errors.Is(err, ledger.ErrReversalOfReversal) {
		t.Errorf("reversal of a reversal: err = %v, want ErrReversalOfReversal", err)
	}
	if _, err := l.reverse(t, unit, value.NewID(), reason, l.today, approval()); !errors.Is(err, ledger.ErrJournalNotFound) {
		t.Errorf("unknown journal: err = %v, want ErrJournalNotFound", err)
	}
	if n := l.count(t, "ledger_journal"); n != 2 {
		t.Errorf("%d journals, want 2", n)
	}
}

// AC-010: a reversal that would leave a student negative is refused.
func TestLedgerReverseRefusesNegative(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	id, err := l.post(t, unit, l.deposit(cash, student, 10_000))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.post(t, unit, l.withdrawal(cash, student, 6_000)); err != nil {
		t.Fatal(err)
	}
	_, err = l.reverse(t, unit, id, reason, l.today, approval())
	var ib *ledger.InsufficientBalanceError
	if !errors.As(err, &ib) || ib.Shortfall != 6_000 {
		t.Fatalf("err = %v, want insufficient balance short 6000", err)
	}
	if n := l.count(t, "ledger_journal"); n != 2 {
		t.Errorf("%d journals, want 2", n)
	}
}

// AC-011: no posting into a locked day or the future.
func TestLedgerNoPostingIntoLockedDayOrFuture(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	yesterday, tomorrow := l.today.AddDays(-1), l.today.AddDays(1)
	if err := l.lockThrough(t, unit, yesterday); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		on   value.Date
		want error
	}{{yesterday, ledger.ErrDayLocked}, {tomorrow, ledger.ErrDateOutOfRange}, {l.today, nil}} {
		j := l.deposit(cash, student, 1_000)
		j.On = c.on
		if _, err := l.post(t, unit, j); !errors.Is(err, c.want) {
			t.Errorf("post on %s: err = %v, want %v", c.on, err, c.want)
		}
	}
	id, err := l.post(t, unit, l.deposit(cash, student, 2_000))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.reverse(t, unit, id, reason, tomorrow, approval()); !errors.Is(err, ledger.ErrDateOutOfRange) {
		t.Errorf("reversal dated tomorrow: err = %v, want ErrDateOutOfRange", err)
	}
	if _, err := l.reverse(t, unit, id, reason, yesterday, approval()); !errors.Is(err, ledger.ErrDayLocked) {
		t.Errorf("reversal dated in the locked day: err = %v, want ErrDayLocked", err)
	}
}

// AC-012: a daily close waits for a posting in flight.
func TestLedgerLockThroughWaitsForPostingInFlight(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	// A committed posting first, so the period row exists and the close
	// waits on the posting's row lock, not on an uncommitted insert.
	if _, err := l.post(t, unit, l.deposit(cash, student, 500)); err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.With(context.Background(), tenancy.Scope{Subject: "test", Unit: unit, Write: true})
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if _, err := l.book.Post(ctx, tx, l.deposit(cash, student, 1_000)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- l.lockThrough(t, unit, l.today) }()
	l.waitForLockWait(t, done)
	select {
	case err := <-done:
		t.Fatalf("LockThrough returned %v while a posting was in flight", err)
	case <-time.After(500 * time.Millisecond):
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("LockThrough after commit: %v", err)
	}
	if err := l.lockThrough(t, unit, l.today.AddDays(-1)); !errors.Is(err, ledger.ErrDateOutOfRange) {
		t.Errorf("lock an earlier day: err = %v, want ErrDateOutOfRange", err)
	}
	if err := l.lockThrough(t, unit, l.today.AddDays(1)); !errors.Is(err, ledger.ErrDateOutOfRange) {
		t.Errorf("lock a future day: err = %v, want ErrDateOutOfRange", err)
	}
	if got := l.openDay(t, unit); got != l.today.AddDays(1) {
		t.Errorf("open day = %s, want %s", got, l.today.AddDays(1))
	}
	var locked value.Date
	var ok bool
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		locked, ok, err = l.book.LockedThrough(ctx, tx)
		return err
	}); err != nil || !ok || locked != l.today {
		t.Errorf("locked through = %s, %v, %v; want %s", locked, ok, err, l.today)
	}
}

// The caller's posting calendar decides the open day after today is locked.
func TestLedgerNextPostingDayFollowsCalendar(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	monday := l.today.AddDays(3)
	l.book.SetNextPostingDay(func(context.Context, value.Date) (value.Date, error) { return monday, nil })
	if err := l.lockThrough(t, unit, l.today); err != nil {
		t.Fatal(err)
	}
	if got := l.openDay(t, unit); got != monday {
		t.Errorf("open day = %s, want %s", got, monday)
	}
}

// FR-008: a reversal never lands before its original. A calendar can date a
// journal to Monday after a Friday close; a reversal on Saturday is refused.
func TestLedgerReverseNeverBeforeOriginal(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	monday := l.today.AddDays(3)
	l.book.SetNextPostingDay(func(context.Context, value.Date) (value.Date, error) { return monday, nil })
	if err := l.lockThrough(t, unit, l.today); err != nil {
		t.Fatal(err)
	}
	j := l.deposit(cash, student, 50_000)
	j.On = monday
	id, err := l.post(t, unit, j)
	if err != nil {
		t.Fatal(err)
	}
	l.book.SetNextPostingDay(nil)
	saturday := l.openDay(t, unit)
	if !saturday.Before(monday) {
		t.Fatalf("open day = %s, want a day before %s", saturday, monday)
	}
	if _, err := l.reverse(t, unit, id, reason, saturday, approval()); !errors.Is(err, ledger.ErrDateOutOfRange) {
		t.Errorf("reversal dated before its original: error = %v, want ErrDateOutOfRange", err)
	}
	if n := l.count(t, "ledger_journal"); n != 1 {
		t.Errorf("journals = %d, want 1", n)
	}
}

// waitForLockWait returns once a backend in this database waits on a row
// lock, failing if done fires first or no wait shows within five seconds.
func (l *ledgerDB) waitForLockWait(t *testing.T, done <-chan error) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			t.Fatalf("LockThrough returned %v before waiting on a lock", err)
		default:
		}
		var waiting int
		err := l.pool.QueryRow(context.Background(),
			`SELECT count(*) FROM pg_stat_activity
			 WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting)
		if err != nil {
			t.Fatal(err)
		}
		if waiting > 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("LockThrough never waited on a lock")
}

// AC-009: the second requester must see the winning reversal after waiting
// for the account locks, even when both approvals are valid.
func TestLedgerConcurrentReversal(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	id, err := l.post(t, unit, l.deposit(cash, student, 1000))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var errs [2]error
	start := make(chan struct{})
	for i := range errs {
		wg.Go(func() {
			<-start
			_, errs[i] = l.reverse(t, unit, id, reason, l.today, approval())
		})
	}
	close(start)
	wg.Wait()
	if errs[0] != nil {
		errs[0], errs[1] = errs[1], errs[0]
	}
	if errs[0] != nil || !errors.Is(errs[1], ledger.ErrAlreadyReversed) {
		t.Fatalf("reversals returned %v, want one success and one ErrAlreadyReversed", errs)
	}
	if l.count(t, "ledger_journal") != 2 || l.account(t, unit, student).Balance != 0 || l.account(t, unit, cash).Balance != 0 {
		t.Fatal("expected the deposit and exactly one offsetting reversal")
	}
}
