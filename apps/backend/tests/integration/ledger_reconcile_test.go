//go:build integration

package integration

import (
	"context"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// reconcile runs ledger.Reconcile for unit the way the job does: a
// REPEATABLE READ READ ONLY transaction with scope's read-only view.
func (l *ledgerDB) reconcile(t *testing.T, scope, unit value.ID) (ledger.Report, error) {
	t.Helper()
	ctx := tenancy.With(context.Background(), tenancy.Scope{Subject: "test", Unit: scope})
	tx, err := l.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	return ledger.Reconcile(ctx, tx, unit)
}

// tamper runs stmt as the superuser with user triggers off, the way an
// operator bypassing the engine would.
func (l *ledgerDB) tamper(t *testing.T, stmt string, args ...any) {
	t.Helper()
	ctx := context.Background()
	tx, err := l.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL session_replication_role = replica"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, stmt, args...); err != nil {
		t.Fatalf("tamper %q: %v", stmt, err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

func (l *ledgerDB) postings(t *testing.T, account ledger.AccountID) []value.ID {
	t.Helper()
	rows, err := l.owner.Query(context.Background(),
		`SELECT id FROM finance.ledger_posting WHERE account_id = $1 ORDER BY created_at, id`, account)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func find(r ledger.Report, check string) (ledger.Difference, bool) {
	for _, d := range r.Differences {
		if d.Check == check {
			return d, true
		}
	}
	return ledger.Difference{}, false
}

// AC-015 (engine part): units posted through the engine, a reversal included,
// reconcile with zero differences and the right counts, one unit at a time.
func TestLedgerReconcileCleanUnits(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	a, b := value.NewID(), value.NewID()
	cashA, studentA := accounts(t, l, a)
	cashB, studentB := accounts(t, l, b)
	for range 3 {
		if _, err := l.post(t, a, l.deposit(cashA, studentA, 5000)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.post(t, a, l.withdrawal(cashA, studentA, 2000)); err != nil {
		t.Fatal(err)
	}
	wrong, err := l.post(t, b, l.deposit(cashB, studentB, 9000))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.reverse(t, b, wrong, reason, l.today, approval()); err != nil {
		t.Fatal(err)
	}

	for unit, want := range map[value.ID][3]int32{a: {4, 2, 8}, b: {2, 2, 4}} {
		r, err := l.reconcile(t, unit, unit)
		if err != nil {
			t.Fatal(err)
		}
		got := [3]int32{r.JournalsChecked, r.AccountsChecked, r.PostingsChecked}
		if r.Unit != unit || got != want || r.DifferenceCount != 0 || len(r.Differences) != 0 {
			t.Errorf("unit report = %+v, want counts %v and no differences", r, want)
		}
	}

	if _, err := l.reconcile(t, b, a); err == nil {
		t.Error("a transaction scoped to unit B reconciled unit A")
	}
}

// AC-016 and FR-014: every check finds its kind of tampering, and the
// tampered rows are left as found (BR-010).
func TestLedgerReconcileFindsTampering(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)

	t.Run("balance_mismatch", func(t *testing.T) {
		unit := value.NewID()
		cash, student := accounts(t, l, unit)
		if _, err := l.post(t, unit, l.deposit(cash, student, 5000)); err != nil {
			t.Fatal(err)
		}
		l.tamper(t, `UPDATE finance.ledger_account SET balance = balance + 1000 WHERE id = $1`, student)
		r, err := l.reconcile(t, unit, unit)
		if err != nil {
			t.Fatal(err)
		}
		want := ledger.Difference{Check: ledger.CheckBalanceMismatch, Account: student, Expected: 5000, Actual: 6000}
		if r.DifferenceCount != 1 || len(r.Differences) != 1 || r.Differences[0] != want {
			t.Fatalf("report = %+v, want only %+v", r, want)
		}
		var balance int64
		if err := l.owner.QueryRow(context.Background(), `SELECT balance FROM finance.ledger_account WHERE id = $1`, student).Scan(&balance); err != nil || balance != 6000 {
			t.Errorf("balance after reconcile = %d, %v; want 6000 left as found", balance, err)
		}
	})

	t.Run("journal_unbalanced", func(t *testing.T) {
		unit := value.NewID()
		cash, student := accounts(t, l, unit)
		j, err := l.post(t, unit, l.deposit(cash, student, 5000))
		if err != nil {
			t.Fatal(err)
		}
		l.tamper(t, `UPDATE finance.ledger_posting SET amount = amount + 1 WHERE journal_id = $1 AND account_id = $2`, j, cash)
		r, err := l.reconcile(t, unit, unit)
		if err != nil {
			t.Fatal(err)
		}
		if d, ok := find(r, ledger.CheckJournalUnbalanced); !ok || d.Journal != j || d.Expected != 0 || d.Actual != 1 {
			t.Errorf("report = %+v, want journal %s unbalanced by 1", r, j)
		}
	})

	t.Run("journal_too_few_postings", func(t *testing.T) {
		unit := value.NewID()
		accounts(t, l, unit)
		j := value.NewID()
		l.tamper(t, `INSERT INTO finance.ledger_journal (id, unit_id, source, source_ref, posted_on, recorded_by)
			VALUES ($1, $2, 'finance.teller_deposit', $3, $4, $5)`, j, unit, value.NewID(), l.today, value.NewID())
		r, err := l.reconcile(t, unit, unit)
		if err != nil {
			t.Fatal(err)
		}
		want := ledger.Difference{Check: ledger.CheckJournalTooFewPostings, Journal: j}
		if r.DifferenceCount != 1 || r.Differences[0] != want {
			t.Errorf("report = %+v, want only %+v", r, want)
		}
	})

	t.Run("negative_balance", func(t *testing.T) {
		unit := value.NewID()
		_, student := accounts(t, l, unit)
		var name string
		if err := l.owner.QueryRow(context.Background(), `SELECT conname FROM pg_constraint
			WHERE conrelid = 'finance.ledger_account'::regclass AND pg_get_constraintdef(oid) LIKE '%allow_negative OR%'`).Scan(&name); err != nil {
			t.Fatal(err)
		}
		l.tamper(t, `ALTER TABLE finance.ledger_account DROP CONSTRAINT `+pgx.Identifier{name}.Sanitize())
		l.tamper(t, `UPDATE finance.ledger_account SET balance = -500 WHERE id = $1`, student)
		r, err := l.reconcile(t, unit, unit)
		if err != nil {
			t.Fatal(err)
		}
		if d, ok := find(r, ledger.CheckNegativeBalance); !ok || d.Account != student || d.Actual != -500 {
			t.Errorf("report = %+v, want student at -500", r)
		}
	})

	t.Run("balance_chain_broken", func(t *testing.T) {
		unit := value.NewID()
		cash, student := accounts(t, l, unit)
		for _, amount := range []value.Rupiah{5000, 3000} {
			if _, err := l.post(t, unit, l.deposit(cash, student, amount)); err != nil {
				t.Fatal(err)
			}
		}
		first := l.postings(t, student)[0]
		l.tamper(t, `UPDATE finance.ledger_posting SET balance_after = balance_after + 7 WHERE id = $1`, first)
		r, err := l.reconcile(t, unit, unit)
		if err != nil {
			t.Fatal(err)
		}
		want := ledger.Difference{Check: ledger.CheckBalanceChainBroken, Account: student, Posting: first, Expected: 5000, Actual: 5007}
		if d, ok := find(r, ledger.CheckBalanceChainBroken); !ok || d != want {
			t.Errorf("report = %+v, want %+v first", r, want)
		}
		if _, ok := find(r, ledger.CheckBalanceMismatch); ok {
			t.Errorf("a broken chain with the right balance reported a balance mismatch: %+v", r)
		}
	})

	t.Run("reversal_mismatch", func(t *testing.T) {
		unit := value.NewID()
		cash, student := accounts(t, l, unit)
		small, err := l.post(t, unit, l.deposit(cash, student, 1000))
		if err != nil {
			t.Fatal(err)
		}
		big, err := l.post(t, unit, l.deposit(cash, student, 4000))
		if err != nil {
			t.Fatal(err)
		}
		rev, err := l.reverse(t, unit, small, reason, l.today, approval())
		if err != nil {
			t.Fatal(err)
		}
		l.tamper(t, `UPDATE finance.ledger_journal SET reversal_of = $1 WHERE id = $2`, big, rev)
		r, err := l.reconcile(t, unit, unit)
		if err != nil {
			t.Fatal(err)
		}
		if r.DifferenceCount != 2 {
			t.Fatalf("report = %+v, want two reversal differences", r)
		}
		for _, d := range r.Differences {
			if d.Check != ledger.CheckReversalMismatch || d.Journal != rev || d.Actual+d.Expected == 0 {
				t.Errorf("difference = %+v, want reversal %s not negating its original", d, rev)
			}
		}
	})
}

// FR-015: a report keeps the first 100 differences and counts them all.
func TestLedgerReconcileKeepsFirstHundred(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	accounts(t, l, unit)
	l.tamper(t, `INSERT INTO finance.ledger_journal (id, unit_id, source, source_ref, posted_on, recorded_by)
		SELECT gen_random_uuid(), $1, 'finance.teller_deposit', gen_random_uuid(), $2, gen_random_uuid()
		FROM generate_series(1, 130)`, unit, l.today)
	r, err := l.reconcile(t, unit, unit)
	if err != nil {
		t.Fatal(err)
	}
	if r.DifferenceCount != 130 || len(r.Differences) != 100 || r.JournalsChecked != 130 {
		t.Fatalf("count = %d, kept = %d, journals = %d; want 130, 100, 130", r.DifferenceCount, len(r.Differences), r.JournalsChecked)
	}
	rows, err := l.owner.Query(context.Background(),
		`SELECT id FROM finance.ledger_journal WHERE unit_id = $1 ORDER BY id LIMIT 100`, unit)
	if err != nil {
		t.Fatal(err)
	}
	want, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		t.Fatal(err)
	}
	for i, d := range r.Differences {
		if d.Journal != want[i] {
			t.Fatalf("difference %d is journal %s, want %s: the kept differences are the first 100 by journal ID", i, d.Journal, want[i])
		}
	}
}

// AC-015: a journal committed after the snapshot cannot change the counts or
// the differences until the next run.
func TestLedgerReconcileSnapshot(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Subject: "test", Unit: unit})
	tx, err := l.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	before, err := ledger.Reconcile(ctx, tx, unit)
	if err != nil || before.AccountsChecked != 2 || before.JournalsChecked != 0 || before.DifferenceCount != 0 {
		t.Fatalf("initial snapshot %+v, err %v", before, err)
	}
	if _, err := l.post(t, unit, l.deposit(cash, student, 1000)); err != nil {
		t.Fatal(err)
	}
	again, err := ledger.Reconcile(ctx, tx, unit)
	if err != nil || !reflect.DeepEqual(before, again) {
		t.Fatalf("snapshot changed from %+v to %+v, err %v", before, again, err)
	}
	fresh, err := l.reconcile(t, unit, unit)
	if err != nil || fresh.JournalsChecked != 1 || fresh.PostingsChecked != 2 || fresh.DifferenceCount != 0 {
		t.Fatalf("fresh snapshot %+v, err %v", fresh, err)
	}
}
