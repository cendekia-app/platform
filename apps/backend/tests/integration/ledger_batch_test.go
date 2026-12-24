//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func (l *ledgerDB) postAll(t *testing.T, unit value.ID, js []ledger.Journal) (ids []ledger.JournalID, err error) {
	t.Helper()
	err = l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		ids, err = l.book.PostAll(ctx, tx, js)
		return err
	})
	return ids, err
}

// PostAll leaves what posting the same journals one by one leaves: the same balances, the same balance after every posting, or
// the same refusal with nothing written.
func TestLedgerPostAllMatchesPost(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	rapid.Check(t, func(r *rapid.T) {
		type move struct {
			pupil  int
			amount value.Rupiah
			out    bool
		}
		moves := rapid.SliceOfN(rapid.Custom(func(r *rapid.T) move {
			return move{rapid.IntRange(0, 2).Draw(r, "pupil"), value.Rupiah(rapid.Int64Range(1, 1000).Draw(r, "amount")), rapid.IntRange(0, 4).Draw(r, "out") == 0}
		}), 1, 12).Draw(r, "moves")
		var errs [2]error
		var afters [2][]int64
		var ends [2][]value.Rupiah
		for side := range 2 {
			unit := value.NewID()
			cash := l.ensure(t, unit, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: value.NewID()})
			pupils := make([]ledger.AccountID, 3)
			for i := range pupils {
				pupils[i] = l.ensure(t, unit, ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStudent, HolderID: value.NewID()})
			}
			js := make([]ledger.Journal, len(moves))
			for i, m := range moves {
				if js[i] = l.deposit(cash, pupils[m.pupil], m.amount); m.out {
					js[i] = l.withdrawal(cash, pupils[m.pupil], m.amount)
				}
			}
			if side == 0 {
				_, errs[side] = l.postAll(t, unit, js)
			} else {
				errs[side] = l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
					for _, j := range js {
						if _, err := l.book.Post(ctx, tx, j); err != nil {
							return err
						}
					}
					return nil
				})
			}
			for _, a := range append([]ledger.AccountID{cash}, pupils...) {
				ends[side] = append(ends[side], l.account(t, unit, a).Balance)
			}
			for _, j := range js {
				rows, err := l.owner.Query(t.Context(), `SELECT p.balance_after FROM finance.ledger_posting p JOIN finance.ledger_journal j ON j.id=p.journal_id WHERE j.source_ref=$1 ORDER BY p.line`, j.SourceRef)
				if err != nil {
					r.Fatal(err)
				}
				after, err := pgx.CollectRows(rows, pgx.RowTo[int64])
				if err != nil {
					r.Fatal(err)
				}
				afters[side] = append(afters[side], after...)
			}
			if report, err := l.reconcile(t, unit, unit); err != nil || report.DifferenceCount != 0 {
				r.Fatalf("report %+v, err %v", report, err)
			}
		}
		if (errs[0] == nil) != (errs[1] == nil) || isShortfall(errs[0]) != isShortfall(errs[1]) || !slices.Equal(ends[0], ends[1]) || !slices.Equal(afters[0], afters[1]) {
			r.Fatalf("together: %v %v %v\none by one: %v %v %v", errs[0], ends[0], afters[0], errs[1], ends[1], afters[1])
		}
	})
}

func TestLedgerPostAllRefusesTheWhole(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	strangerCash, _ := accounts(t, l, value.NewID())
	posted := l.deposit(cash, student, 100)
	if _, err := l.post(t, unit, posted); err != nil {
		t.Fatal(err)
	}
	good, twice := l.deposit(cash, student, 5), l.deposit(cash, student, 7)
	lopsided := l.deposit(cash, student, 5)
	lopsided.Postings[0].Amount++
	tomorrow := l.deposit(cash, student, 5)
	tomorrow.On = l.today.AddDays(1)
	wrongSource := l.deposit(cash, student, 5)
	wrongSource.Source = ledger.SourceFeeInvoice
	for name, tc := range map[string]struct {
		bad  []ledger.Journal
		want error
	}{
		"posted before":       {[]ledger.Journal{posted}, ledger.ErrSourceConflict},
		"twice in one call":   {[]ledger.Journal{twice, twice}, ledger.ErrSourceConflict},
		"does not balance":    {[]ledger.Journal{lopsided}, nil},
		"a later day":         {[]ledger.Journal{tomorrow}, ledger.ErrDateOutOfRange},
		"another unit's cash": {[]ledger.Journal{l.deposit(strangerCash, student, 5)}, ledger.ErrAccountNotFound},
		"not for this source": {[]ledger.Journal{wrongSource}, ledger.ErrInvalidJournal},
		"more than there is":  {[]ledger.Journal{l.withdrawal(cash, student, 1000)}, nil},
	} {
		_, err := l.postAll(t, unit, append([]ledger.Journal{good}, tc.bad...))
		if err == nil || tc.want != nil && !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
	}
	if n, a := l.count(t, "ledger_journal"), l.account(t, unit, student); n != 1 || a.Balance != 100 {
		t.Fatalf("%d journals and balance %d, want what was there before", n, a.Balance)
	}
}

// The five-second budget covers every account of the call together, also when one lock frees up on the way.
func TestLedgerPostAllLockBudgetSpansAllAccounts(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	first, second := cash, student
	if bytes.Compare(second[:], first[:]) < 0 {
		first, second = second, first
	}
	var wg sync.WaitGroup
	releaseFirst, releaseSecond := make(chan struct{}), make(chan struct{})
	l.hold(t, unit, first, releaseFirst, &wg)
	l.hold(t, unit, second, releaseSecond, &wg)
	start := time.Now()
	time.AfterFunc(3*time.Second, func() { close(releaseFirst) })
	defer func() { close(releaseSecond); wg.Wait() }()
	_, err := l.postAll(t, unit, []ledger.Journal{l.deposit(cash, student, 1_000), l.deposit(cash, student, 2_000)})
	if elapsed := time.Since(start); !errors.Is(err, ledger.ErrBusy) || elapsed < 4*time.Second || elapsed > 6*time.Second {
		t.Fatalf("PostAll gave up after %s with %v, want ErrBusy after about 5s", elapsed.Round(time.Millisecond), err)
	}
}

// Calls that share accounts in opposite orders wait for each other instead of deadlocking. ErrBusy also stands for a deadlock.
func TestLedgerPostAllOppositeOrders(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, a := accounts(t, l, unit)
	_, b := accounts(t, l, unit)
	for range 50 {
		var wg sync.WaitGroup
		var errs [3]error
		wg.Go(func() {
			_, errs[0] = l.postAll(t, unit, []ledger.Journal{l.deposit(cash, a, 1), l.deposit(cash, b, 1)})
		})
		wg.Go(func() {
			_, errs[1] = l.postAll(t, unit, []ledger.Journal{l.deposit(cash, b, 1), l.deposit(cash, a, 1)})
		})
		wg.Go(func() { _, errs[2] = l.post(t, unit, l.deposit(cash, b, 1)) })
		wg.Wait()
		if err := errors.Join(errs[:]...); err != nil {
			t.Fatal(err)
		}
	}
	if r, err := l.reconcile(t, unit, unit); err != nil || r.DifferenceCount != 0 || r.JournalsChecked != 250 {
		t.Fatalf("report %+v, err %v", r, err)
	}
}

func TestLedgerEnsureAccountsFindsAndOpens(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit, known, fresh := value.NewID(), value.NewID(), value.NewID()
	spec := ledger.AccountSpec{Kind: ledger.KindFeeReceivable, Holder: ledger.HolderStudent, HolderID: known}
	first := l.ensure(t, unit, spec)
	elsewhere := l.ensure(t, value.NewID(), spec)
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		got, err := l.book.EnsureAccounts(ctx, tx, spec.Kind, spec.Holder, []value.ID{fresh, known, fresh})
		if err != nil || len(got) != 2 || got[known] != first || got[known] == elsewhere || got[fresh] == (value.ID{}) {
			t.Errorf("accounts %v, err %v", got, err)
		}
		if _, err := l.book.EnsureAccounts(ctx, tx, spec.Kind, spec.Holder, []value.ID{{}}); !errors.Is(err, ledger.ErrInvalidAccount) {
			t.Errorf("no holder: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
