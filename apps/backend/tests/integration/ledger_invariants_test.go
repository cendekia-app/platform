//go:build integration

package integration

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// AC-006. Reject even ErrBusy here because it also maps PostgreSQL deadlocks.
func TestLedgerOppositeOrders(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	if _, err := l.post(t, unit, l.deposit(cash, student, 1000)); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		start := make(chan struct{})
		var wg sync.WaitGroup
		var results [2]error
		for i, j := range []ledger.Journal{l.deposit(cash, student, 1), l.withdrawal(cash, student, 1)} {
			wg.Go(func() {
				<-start
				_, results[i] = l.post(t, unit, j)
			})
		}
		close(start)
		wg.Wait()
		if err := errors.Join(results[:]...); err != nil {
			t.Fatal(err)
		}
	}
	r, err := l.reconcile(t, unit, unit)
	if err != nil || r.DifferenceCount != 0 || r.JournalsChecked != 401 {
		t.Fatalf("report %+v, err %v", r, err)
	}
}

// AC-021 checks SQLSTATE, so a syntax error or a missing row cannot pass.
func TestLedgerAppendOnlyRoles(t *testing.T) {
	t.Parallel()
	n := newNightlyDB(t)
	unit, _ := n.unitWithDeposit(t)
	if run, err := n.nightly().Run(t.Context()); err != nil || run.OK != 1 {
		t.Fatalf("run %+v, err %v", run, err)
	}
	for _, table := range []string{"finance.ledger_journal", "finance.ledger_posting", "finance.ledger_reconciliation"} {
		for _, stmt := range []string{"UPDATE " + table + " SET id=id", "DELETE FROM " + table, "TRUNCATE " + table + " CASCADE"} {
			err := n.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
				_, err := tx.Exec(ctx, stmt)
				return err
			})
			if !isPrivilegeError(err) {
				t.Errorf("app %s: %v", stmt, err)
			}
			if _, err := n.owner.Exec(t.Context(), stmt); !isPrivilegeError(err) {
				t.Errorf("owner %s: %v", stmt, err)
			}
		}
	}
}

// AC-029 exercises the caller transaction with a real audit append. The
// finance savings adapter switches to Book.Post in ST-11.5.
func TestLedgerCallerAuditAtomicity(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	l := ledgerDBOn(t, d)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	fault := errors.New("fault before commit")
	for _, tc := range []struct {
		fault error
		want  int
	}{{fault, 0}, {nil, 1}} {
		err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
			id, err := l.book.Post(ctx, tx, l.deposit(cash, student, 500))
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `SELECT audit.append_entry(NULL,'staff','test','treasurer',NULL,NULL,
 'finance.deposit','ledger.journal',$1,'[]',NULL)`, id); err != nil {
				return err
			}
			return tc.fault
		})
		if !errors.Is(err, tc.fault) {
			t.Fatal(err)
		}
		assertChain(t, l.owner, unit, tc.want)
		if got := l.count(t, "ledger_journal"); got != tc.want {
			t.Fatalf("journals %d, want %d", got, tc.want)
		}
	}
}

// AC-026. Each of ten batches draws 100 independent histories by default.
// A fresh unit per history also isolates rapid's shrinking attempts.
func TestLedgerHistories(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	for range 10 {
		t.Run("P2-P8", func(t *testing.T) {
			t.Parallel()
			rapid.Check(t, func(r *rapid.T) { checkHistory(t, r, l) })
		})
	}
}

func checkHistory(t *testing.T, r *rapid.T, l *ledgerDB) {
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	amount := value.Rupiah(rapid.Int64Range(1, 1_000_000).Draw(r, "deposit"))
	j := l.deposit(cash, student, amount)
	j.On = l.today.AddDays(-1)
	id, err := l.post(t, unit, j)
	if err != nil {
		r.Fatal(err)
	}
	if replay, err := l.post(t, unit, j); err != nil || id != replay {
		r.Fatalf("replay %v, err %v", replay, err)
	}
	if _, err := l.post(t, unit, l.withdrawal(cash, student, amount+1)); !isShortfall(err) {
		r.Fatalf("overdraft: %v", err)
	}
	for _, account := range []ledger.AccountID{cash, student} {
		if got := l.account(t, unit, account).Balance; got != amount {
			r.Fatalf("after replay and refusal: %d, want %d", got, amount)
		}
	}
	want := additionalPosts(t, r, l, unit, cash, student)
	checkReversal(t, r, l, unit, id)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Subject: "test", Unit: unit})
	for _, account := range []ledger.AccountID{cash, student} {
		if got := l.account(t, unit, account).Balance; got != want {
			r.Fatalf("balance %d, want %d", got, want)
		}
		for offset, expected := range map[int]value.Rupiah{-2: 0, -1: amount, 0: want} {
			got, err := l.book.Balance(ctx, account, l.today.AddDays(offset))
			if err != nil || got != expected {
				r.Fatalf("day %d: %d, want %d, err %v", offset, got, expected, err)
			}
		}
	}
	// Reconcile independently sums postings on each normal side, checks
	// every journal nets to zero and checks every balance_after link.
	report, err := l.reconcile(t, unit, unit)
	if err != nil || report.DifferenceCount != 0 {
		r.Fatalf("report %+v, err %v", report, err)
	}
}

// Keep the original deposit available for reversal while varying the
// other postings on both accounts.
func additionalPosts(t *testing.T, r *rapid.T, l *ledgerDB, unit value.ID, cash, student ledger.AccountID) value.Rupiah {
	var balance value.Rupiah
	for _, amount := range rapid.SliceOfN(rapid.Int64Range(1, 500), 1, 5).Draw(r, "changes") {
		change := value.Rupiah(amount)
		next := l.deposit(cash, student, change)
		if change <= balance && rapid.Bool().Draw(r, "withdraw") {
			next = l.withdrawal(cash, student, change)
			change = -change
		}
		if _, err := l.post(t, unit, next); err != nil {
			r.Fatal(err)
		}
		balance += change
	}
	return balance
}

func isShortfall(err error) bool {
	var short *ledger.InsufficientBalanceError
	return errors.As(err, &short)
}

func checkReversal(t *testing.T, r *rapid.T, l *ledgerDB, unit value.ID, id ledger.JournalID) {

	rev, err := l.reverse(t, unit, id, reason, l.today, approval())
	if err != nil {
		r.Fatal(err)
	}
	for target, want := range map[ledger.JournalID]error{id: ledger.ErrAlreadyReversed, rev: ledger.ErrReversalOfReversal} {
		if _, err := l.reverse(t, unit, target, reason, l.today, approval()); !errors.Is(err, want) {
			r.Fatalf("reverse: %v, want %v", err, want)
		}
	}
}
