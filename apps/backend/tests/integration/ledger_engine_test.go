//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// ledgerDB is one migrated database with the engine bound to finance's schema.
type ledgerDB struct {
	pool  *pgxpool.Pool
	owner *pgxpool.Pool
	book  *ledger.Book
	clock value.Clock
	today value.Date
}

func newLedgerDB(t *testing.T) *ledgerDB {
	t.Helper()
	return ledgerDBOn(t, pg.NewDatabase(t))
}

// ledgerDBOn migrates finance into d and binds the engine to it.
func ledgerDBOn(t *testing.T, d *testpg.Database) *ledgerDB {
	t.Helper()
	migrate(t, d.OwnerURL, finance.Module)
	pool, err := db.OpenPool(context.Background(), d.AppURL, finance.Name, 30)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	now := time.Date(2027, 1, 12, 3, 0, 0, 0, time.UTC) // 10:00 in Jakarta
	clock := value.FixedClock{T: now}
	return &ledgerDB{pool: pool, owner: d.Owner, book: ledger.NewBook(pool, clock), clock: clock, today: value.Today(clock)}
}

// in runs fn in a transaction scoped to write to unit, committing when fn
// returns nil and rolling back otherwise.
func (l *ledgerDB) in(t *testing.T, unit value.ID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	t.Helper()
	ctx := tenancy.With(context.Background(), tenancy.Scope{Subject: "test", Unit: unit, Write: true})
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (l *ledgerDB) ensure(t *testing.T, unit value.ID, s ledger.AccountSpec) ledger.AccountID {
	t.Helper()
	var id ledger.AccountID
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		id, err = l.book.EnsureAccount(ctx, tx, s)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return id
}

func (l *ledgerDB) post(t *testing.T, unit value.ID, j ledger.Journal) (ledger.JournalID, error) {
	t.Helper()
	var id ledger.JournalID
	err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		id, err = l.book.Post(ctx, tx, j)
		return err
	})
	return id, err
}

func (l *ledgerDB) account(t *testing.T, unit value.ID, id ledger.AccountID) ledger.Account {
	t.Helper()
	var a ledger.Account
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		a, err = l.book.Account(ctx, tx, id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return a
}

func (l *ledgerDB) count(t *testing.T, table string) int {
	t.Helper()
	var n int
	if err := l.owner.QueryRow(context.Background(), `SELECT count(*) FROM finance.`+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// deposit is a teller deposit: cash up on the custodian, the student's balance up.
func (l *ledgerDB) deposit(cash, student ledger.AccountID, amount value.Rupiah) ledger.Journal {
	return ledger.Journal{
		Source: ledger.SourceTellerDeposit, SourceRef: value.NewID(), On: l.today, Memo: "Setoran tunai",
		RecordedBy: value.NewID(),
		Postings:   []ledger.Posting{{Account: cash, Amount: amount}, {Account: student, Amount: -amount}},
	}
}

// withdrawal takes money off the student's balance first, then the custodian's cash.
func (l *ledgerDB) withdrawal(cash, student ledger.AccountID, amount value.Rupiah) ledger.Journal {
	return ledger.Journal{
		Source: "finance.withdrawal", SourceRef: value.NewID(), On: l.today, RecordedBy: value.NewID(),
		Postings: []ledger.Posting{{Account: student, Amount: amount}, {Account: cash, Amount: -amount}},
	}
}

func accounts(t *testing.T, l *ledgerDB, unit value.ID) (cash, student ledger.AccountID) {
	t.Helper()
	cash = l.ensure(t, unit, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: value.NewID()})
	student = l.ensure(t, unit, ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStudent, HolderID: value.NewID()})
	return cash, student
}

// AC-001: a balanced journal posts and moves both balances on their normal side.
func TestLedgerPostMovesBothBalances(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	id, err := l.post(t, unit, l.deposit(cash, student, 10_000))
	if err != nil {
		t.Fatal(err)
	}
	if got := l.account(t, unit, cash).Balance; got != 10_000 {
		t.Errorf("custody balance = %d, want 10000", got)
	}
	if got := l.account(t, unit, student).Balance; got != 10_000 {
		t.Errorf("student balance = %d, want 10000", got)
	}
	var v ledger.JournalView
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		v, err = l.book.Journal(ctx, tx, id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(v.Postings) != 2 {
		t.Fatalf("journal has %d movements, want 2", len(v.Postings))
	}
	for _, m := range v.Postings {
		if m.BalanceAfter != 10_000 || m.Change != 10_000 {
			t.Errorf("movement on %s: change %d, balance after %d; want 10000 and 10000", m.Account, m.Change, m.BalanceAfter)
		}
	}
	if v.Source != ledger.SourceTellerDeposit || v.On != l.today || v.Memo != "Setoran tunai" {
		t.Errorf("journal view = %+v", v)
	}
}

// AC-002: malformed journals write nothing.
func TestLedgerPostRefusesMalformedJournals(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	base := l.deposit(cash, student, 1_000)
	cases := []struct {
		name     string
		postings []ledger.Posting
		want     error
	}{
		{"one posting", []ledger.Posting{{Account: cash, Amount: 1}}, ledger.ErrTooFewPostings},
		{"zero amount", []ledger.Posting{{Account: cash, Amount: 0}, {Account: student, Amount: 0}}, ledger.ErrZeroPosting},
		{"too large", []ledger.Posting{{Account: cash, Amount: ledger.MaxPostingAmount + 1}, {Account: student, Amount: -ledger.MaxPostingAmount - 1}}, ledger.ErrAmountOutOfRange},
		{"same account twice", []ledger.Posting{{Account: cash, Amount: 1}, {Account: cash, Amount: -1}}, ledger.ErrDuplicateAccount},
		{"sum Rp1", []ledger.Posting{{Account: cash, Amount: 2}, {Account: student, Amount: -1}}, ledger.ErrUnbalanced},
	}
	for _, c := range cases {
		j := base
		j.SourceRef, j.Postings = value.NewID(), c.postings
		if _, err := l.post(t, unit, j); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if n := l.count(t, "ledger_journal"); n != 0 {
		t.Errorf("%d journals written, want 0", n)
	}
	if n := l.count(t, "ledger_posting"); n != 0 {
		t.Errorf("%d postings written, want 0", n)
	}
}

// AC-003: a protected account never goes negative.
func TestLedgerPostRefusesNegativeBalance(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	if _, err := l.post(t, unit, l.deposit(cash, student, 5_000)); err != nil {
		t.Fatal(err)
	}
	_, err := l.post(t, unit, l.withdrawal(cash, student, 7_000))
	var ib *ledger.InsufficientBalanceError
	if !errors.As(err, &ib) || ib.Account != student || ib.Balance != 5_000 || ib.Shortfall != 2_000 {
		t.Fatalf("err = %v, want insufficient balance 5000 short 2000 on the student", err)
	}
	if got := l.account(t, unit, student).Balance; got != 5_000 {
		t.Errorf("student balance = %d, want 5000", got)
	}
}

// AC-004: the same source posted twice records once, and a different journal under it is refused.
func TestLedgerPostIsIdempotentBySource(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	j := l.deposit(cash, student, 10_000)
	first, err := l.post(t, unit, j)
	if err != nil {
		t.Fatal(err)
	}
	again, err := l.post(t, unit, j)
	if err != nil || again != first {
		t.Errorf("replay = %s, %v; want %s, nil", again, err, first)
	}
	other := l.deposit(cash, student, 20_000)
	other.SourceRef = j.SourceRef
	if _, err := l.post(t, unit, other); !errors.Is(err, ledger.ErrSourceConflict) {
		t.Errorf("different amount: err = %v, want ErrSourceConflict", err)
	}
	if n := l.count(t, "ledger_journal"); n != 1 {
		t.Errorf("%d journals, want 1", n)
	}
	if got := l.account(t, unit, student).Balance; got != 10_000 {
		t.Errorf("student balance = %d, want 10000", got)
	}

	// Two first posts of one source ref at the same time: both get one ID.
	j = l.deposit(cash, student, 1_000)
	ids := make([]ledger.JournalID, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range 2 {
		wg.Go(func() { ids[i], errs[i] = l.post(t, unit, j) })
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || ids[0] != ids[1] {
		t.Errorf("concurrent replay: ids %v, errors %v; want one ID and no error", ids, errs)
	}
	if got := l.account(t, unit, student).Balance; got != 11_000 {
		t.Errorf("student balance = %d, want 11000", got)
	}
}

// AC-005: parallel debits never overdraw.
func TestLedgerParallelDebitsNeverOverdraw(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	if _, err := l.post(t, unit, l.deposit(cash, student, 100_000)); err != nil {
		t.Fatal(err)
	}
	errs := make([]error, 20)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = l.post(t, unit, l.withdrawal(cash, student, 10_000)) })
	}
	wg.Wait()
	ok, short := 0, 0
	for _, err := range errs {
		var ib *ledger.InsufficientBalanceError
		switch {
		case err == nil:
			ok++
		case errors.As(err, &ib):
			short++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if ok != 10 || short != 10 {
		t.Errorf("%d committed and %d refused, want 10 and 10", ok, short)
	}
	if got := l.account(t, unit, student).Balance; got != 0 {
		t.Errorf("student balance = %d, want 0", got)
	}
}

// AC-022: an entry cannot reference another unit's account.
func TestLedgerPostCannotReachAnotherUnit(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unitA, unitB := value.NewID(), value.NewID()
	cashA, _ := accounts(t, l, unitA)
	_, studentB := accounts(t, l, unitB)
	if _, err := l.post(t, unitA, l.deposit(cashA, studentB, 1_000)); !errors.Is(err, ledger.ErrAccountNotFound) {
		t.Errorf("err = %v, want ErrAccountNotFound", err)
	}
	err := l.in(t, unitA, func(ctx context.Context, tx pgx.Tx) error {
		journal := value.NewID()
		if _, err := tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by)
			VALUES ($1, 'finance.teller_deposit', $2, $3, $4)`, journal, value.NewID(), l.today, value.NewID()); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO ledger_posting (id, journal_id, line, account_id, amount, posted_on, balance_after)
			VALUES ($1, $2, 1, $3, -1000, $4, 1000), ($5, $2, 2, $6, 1000, $4, 1000)`,
			value.NewID(), journal, studentB, l.today, value.NewID(), cashA)
		return err
	})
	if err == nil {
		t.Error("a raw posting on another unit's account was accepted")
	}
}

// AC-023: accounts are opened once per holder, and only for allowed pairs.
func TestLedgerEnsureAccountOncePerHolder(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit, teacher := value.NewID(), value.NewID()
	spec := ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: teacher}
	if a, b := l.ensure(t, unit, spec), l.ensure(t, unit, spec); a != b {
		t.Errorf("two IDs for one holder: %s and %s", a, b)
	}
	safe := ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe}
	if a, b := l.ensure(t, unit, safe), l.ensure(t, unit, safe); a != b {
		t.Errorf("two IDs for the safe: %s and %s", a, b)
	}
	if n := l.count(t, "ledger_account"); n != 2 {
		t.Errorf("%d accounts, want 2", n)
	}
	err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		_, err := l.book.EnsureAccount(ctx, tx, ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStaff, HolderID: teacher})
		return err
	})
	if !errors.Is(err, ledger.ErrInvalidAccount) {
		t.Errorf("student_savings for staff: err = %v, want ErrInvalidAccount", err)
	}
}

// AC-024: a closed account takes nothing and closes only at zero.
func TestLedgerCloseAccountOnlyAtZero(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	if _, err := l.post(t, unit, l.deposit(cash, student, 2_000)); err != nil {
		t.Fatal(err)
	}
	closeIt := func() error {
		return l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error { return l.book.CloseAccount(ctx, tx, student) })
	}
	if err := closeIt(); !errors.Is(err, ledger.ErrBalanceNotZero) {
		t.Errorf("close at Rp2.000: err = %v, want ErrBalanceNotZero", err)
	}
	if _, err := l.post(t, unit, l.withdrawal(cash, student, 2_000)); err != nil {
		t.Fatal(err)
	}
	if err := closeIt(); err != nil {
		t.Fatalf("close at zero: %v", err)
	}
	if a := l.account(t, unit, student); a.Status != ledger.AccountClosed || a.ClosedAt.IsZero() {
		t.Errorf("account after close = %+v", a)
	}
	if _, err := l.post(t, unit, l.deposit(cash, student, 1_000)); !errors.Is(err, ledger.ErrAccountClosed) {
		t.Errorf("post to closed account: err = %v, want ErrAccountClosed", err)
	}
}

// FR-008 for Post: no journal dated after the open day.
func TestLedgerPostRefusesFutureDay(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	j := l.deposit(cash, student, 1_000)
	j.On = l.today.AddDays(1)
	if _, err := l.post(t, unit, j); !errors.Is(err, ledger.ErrDateOutOfRange) {
		t.Errorf("err = %v, want ErrDateOutOfRange", err)
	}
	var open value.Date
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		open, err = l.book.OpenDay(ctx, tx)
		return err
	}); err != nil || open != l.today {
		t.Errorf("open day = %s, %v; want %s", open, err, l.today)
	}
}

// BR-001: journals and postings are append-only, the table owner included, and
// a journal that does not balance never commits, whoever writes it.
func TestLedgerTablesAreAppendOnlyAndBalanced(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	id, err := l.post(t, unit, l.deposit(cash, student, 1_000))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for name, stmt := range map[string]string{
		"update journal":   `UPDATE finance.ledger_journal SET memo = 'x' WHERE id = '` + id.String() + `'`,
		"delete journal":   `DELETE FROM finance.ledger_journal WHERE id = '` + id.String() + `'`,
		"update posting":   `UPDATE finance.ledger_posting SET amount = 1 WHERE journal_id = '` + id.String() + `'`,
		"delete posting":   `DELETE FROM finance.ledger_posting WHERE journal_id = '` + id.String() + `'`,
		"truncate posting": `TRUNCATE finance.ledger_posting CASCADE`,
	} {
		if _, err := l.owner.Exec(ctx, stmt); err == nil {
			t.Errorf("%s: the owner succeeded, want a refusal", name)
		}
	}
	err = l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		journal := value.NewID()
		if _, err := tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by)
			VALUES ($1, 'finance.teller_deposit', $2, $3, $4)`, journal, value.NewID(), l.today, value.NewID()); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO ledger_posting (id, journal_id, line, account_id, amount, posted_on, balance_after)
			VALUES ($1, $2, 1, $3, 1000, $4, 1000)`, value.NewID(), journal, cash, l.today)
		return err
	})
	if err == nil {
		t.Error("a journal with one posting committed")
	}
}

// BR-001: postings that sum to something other than zero never commit, even
// when a journal has more than one of them.
func TestLedgerJournalMustSumToZero(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	var insertErr error
	err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		journal := value.NewID()
		if _, insertErr = tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by)
			VALUES ($1, 'finance.teller_deposit', $2, $3, $4)`, journal, value.NewID(), l.today, value.NewID()); insertErr != nil {
			return insertErr
		}
		_, insertErr = tx.Exec(ctx, `INSERT INTO ledger_posting (id, journal_id, line, account_id, amount, posted_on, balance_after)
			VALUES ($1, $2, 1, $3, 1000, $4, 1000), ($5, $2, 2, $6, -500, $4, 500)`,
			value.NewID(), journal, cash, l.today, value.NewID(), student)
		return insertErr
	})
	if insertErr != nil {
		t.Fatalf("the inserts failed before commit: %v", insertErr)
	}
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23514" {
		t.Errorf("commit error = %v, want check_violation (23514)", err)
	}
	if n := l.count(t, "ledger_journal"); n != 0 {
		t.Errorf("journals after the refused commit = %d, want 0", n)
	}
}

// BR-001: a committed journal is final; a later transaction cannot add
// postings to it, even a pair that balances.
func TestLedgerCommittedJournalTakesNoPostings(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	id, err := l.post(t, unit, l.deposit(cash, student, 1_000))
	if err != nil {
		t.Fatal(err)
	}
	err = l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO ledger_posting (id, journal_id, line, account_id, amount, posted_on, balance_after)
			VALUES ($1, $2, 3, $3, 500, $4, 1500), ($5, $2, 4, $6, -500, $4, 1500)`,
			value.NewID(), id, cash, l.today, value.NewID(), student)
		return err
	})
	if !refused(err) {
		t.Errorf("adding a balanced pair to a committed journal: err = %v, want insufficient_privilege", err)
	}
	err = l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by, created_xact)
			VALUES ($1, 'finance.teller_deposit', $2, $3, $4, '1')`, value.NewID(), value.NewID(), l.today, value.NewID())
		return err
	})
	if !refused(err) {
		t.Errorf("setting created_xact: err = %v, want insufficient_privilege", err)
	}
}

// A direct writer cannot leave a journal that Book would not have written:
// postings dated off their journal's day, postings that never reached the
// account balances, or a day no reader can decode.
func TestLedgerDirectWritesMatchTheEngine(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	write := func(day, postingDay string, apply bool) error {
		return l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
			journal, debit, credit := value.NewID(), value.NewID(), value.NewID()
			if _, err := tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by)
				VALUES ($1, 'finance.teller_deposit', $2, $3::date, $4)`, journal, value.NewID(), day, value.NewID()); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO ledger_posting (id, journal_id, line, account_id, amount, posted_on, balance_after)
				VALUES ($1, $2, 1, $3, 1000, $4::date, 1000), ($5, $2, 2, $6, -1000, $4::date, 1000)`,
				debit, journal, cash, postingDay, credit, student); err != nil {
				return err
			}
			if !apply {
				return nil
			}
			_, err := tx.Exec(ctx, `UPDATE ledger_account a SET balance = 1000, last_posting_id = u.p
				FROM (VALUES ($1::uuid, $2::uuid), ($3::uuid, $4::uuid)) AS u(a, p) WHERE a.id = u.a`,
				cash, debit, student, credit)
			return err
		})
	}
	today, yesterday := l.today.String(), l.today.AddDays(-1).String()
	var pg *pgconn.PgError
	if err := write(today, yesterday, true); !errors.As(err, &pg) || pg.Code != "23503" {
		t.Errorf("postings dated off their journal's day: err = %v, want foreign_key_violation (23503)", err)
	}
	if err := write(today, today, false); !errors.As(err, &pg) || pg.Code != "23514" {
		t.Errorf("postings not applied to the balances: err = %v, want check_violation (23514)", err)
	}
	if err := write("10000-01-01", "10000-01-01", true); !errors.As(err, &pg) || pg.Code != "23514" {
		t.Errorf("a day past 9999-12-31: err = %v, want check_violation (23514)", err)
	}
	if n := l.count(t, "ledger_journal"); n != 0 {
		t.Errorf("journals after the refused writes = %d, want 0", n)
	}
	if err := write(today, today, true); err != nil {
		t.Errorf("a direct write that matches the engine: %v", err)
	}
}

// checkViolation reports whether err is Postgres refusing a write at commit
// or by a CHECK (23514).
func checkViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514"
}

// A chain of postings has to end at the account's tip: postings that only
// point at each other, with the tip and balance left alone, cannot commit.
func TestLedgerPostingCycleRefused(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	if _, err := l.post(t, unit, l.deposit(cash, student, 5_000)); err != nil {
		t.Fatal(err)
	}
	err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		j1, j2 := value.NewID(), value.NewID()
		if _, err := tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by)
			VALUES ($1, 'finance.teller_deposit', $2, $3, $4), ($5, 'finance.teller_deposit', $6, $3, $4)`,
			j1, value.NewID(), l.today, value.NewID(), j2, value.NewID()); err != nil {
			return err
		}
		c1, c2, s1, s2 := value.NewID(), value.NewID(), value.NewID(), value.NewID()
		_, err := tx.Exec(ctx, `INSERT INTO ledger_posting
				(id, journal_id, line, account_id, amount, posted_on, balance_after, prev_posting_id)
			VALUES ($1, $5, 1, $7, 1000, $9, 6000, $2), ($3, $5, 2, $8, -1000, $9, 6000, $4),
				($2, $6, 1, $7, -1000, $9, 5000, $1), ($4, $6, 2, $8, 1000, $9, 5000, $3)`,
			c1, c2, s1, s2, j1, j2, cash, student, l.today)
		return err
	})
	if !checkViolation(err) {
		t.Errorf("postings in a cycle: err = %v, want check_violation (23514)", err)
	}
	if got := l.account(t, unit, student).Balance; got != 5_000 {
		t.Errorf("student balance after the refused cycle = %d, want 5000", got)
	}
}

// An account's balance and tip move only with its postings, whoever writes them.
func TestLedgerBalanceMovesOnlyWithPostings(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	fresh := l.ensure(t, unit, ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStudent, HolderID: value.NewID()})
	if _, err := l.post(t, unit, l.deposit(cash, student, 5_000)); err != nil {
		t.Fatal(err)
	}
	update := func(query string, args ...any) error {
		return l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, query, args...)
			return err
		})
	}
	cases := []struct {
		name  string
		query string
		args  []any
	}{
		{"balance raised without a journal", `UPDATE ledger_account SET balance = balance + 500 WHERE id = $1`, []any{student}},
		{"tip cleared on an account with postings", `UPDATE ledger_account SET balance = 0, last_posting_id = NULL WHERE id = $1`, []any{student}},
		{"balance set on an account with no posting", `UPDATE ledger_account SET balance = 100 WHERE id = $1`, []any{fresh}},
		{"tip moved to another account's posting", `UPDATE ledger_account a SET last_posting_id = c.last_posting_id
			FROM ledger_account c WHERE a.id = $1 AND c.id = $2`, []any{fresh, cash}},
	}
	for _, c := range cases {
		if err := update(c.query, c.args...); !checkViolation(err) {
			t.Errorf("%s: err = %v, want check_violation (23514)", c.name, err)
		}
	}
	if got := l.account(t, unit, student).Balance; got != 5_000 {
		t.Errorf("student balance after the refused updates = %d, want 5000", got)
	}
}

// A first posting must become the account's tip: raising the balance while
// leaving last_posting_id empty is refused.
func TestLedgerFirstPostingNeedsTheTip(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		journal := value.NewID()
		if _, err := tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by)
			VALUES ($1, 'finance.teller_deposit', $2, $3, $4)`, journal, value.NewID(), l.today, value.NewID()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO ledger_posting (id, journal_id, line, account_id, amount, posted_on, balance_after)
			VALUES ($1, $2, 1, $3, 1000, $4, 1000), ($5, $2, 2, $6, -1000, $4, 1000)`,
			value.NewID(), journal, cash, l.today, value.NewID(), student); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE ledger_account SET balance = 1000 WHERE id IN ($1, $2)`, cash, student)
		return err
	})
	if !checkViolation(err) {
		t.Errorf("first postings with no tip: err = %v, want check_violation (23514)", err)
	}
}

// A lock can never shut posting for good: it cannot pass today's horizon.
func TestLedgerLockCannotPassTheHorizon(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	write := func(day string) error {
		return l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO ledger_period (locked_through) VALUES ($1::date)
				ON CONFLICT (unit_id) DO UPDATE SET locked_through = EXCLUDED.locked_through`, day)
			return err
		})
	}
	for _, day := range []string{"9999-12-31", "9999-12-30", "3000-01-01"} {
		if err := write(day); !checkViolation(err) {
			t.Errorf("lock through %s on insert: err = %v, want check_violation (23514)", day, err)
		}
	}
	if err := l.lockThrough(t, unit, l.today); err != nil {
		t.Fatal(err)
	}
	if err := write("9999-12-31"); !checkViolation(err) {
		t.Errorf("lock moved to 9999-12-31: err = %v, want check_violation (23514)", err)
	}
	if err := write(l.today.AddDays(1).String()); err != nil {
		t.Errorf("lock moved forward one day: %v", err)
	}
}

// refused reports whether err is Postgres refusing the statement (42501).
func refused(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42501"
}

// AC-024: the closing time comes from the book's clock.
func TestLedgerCloseAccountUsesTheClock(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	_, student := accounts(t, l, unit)
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		return l.book.CloseAccount(ctx, tx, student)
	}); err != nil {
		t.Fatal(err)
	}
	want := time.Date(2027, 1, 12, 3, 0, 0, 0, time.UTC)
	if got := l.account(t, unit, student).ClosedAt; !got.Equal(want) {
		t.Errorf("closed at %s, want %s", got, want)
	}
}

// Reads work in a read-only scope, where tenancy.current_unit() is NULL.
func TestLedgerReadsWorkInAReadScope(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	holder := value.NewID()
	cash := l.ensure(t, unit, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: value.NewID()})
	spec := ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStudent, HolderID: holder}
	student := l.ensure(t, unit, spec)
	j := l.deposit(cash, student, 3_000)
	id, err := l.post(t, unit, j)
	if err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.With(context.Background(), tenancy.Scope{Subject: "test", Unit: unit})
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if open, err := l.book.OpenDay(ctx, tx); err != nil || open != l.today {
		t.Errorf("OpenDay = %s, %v; want %s", open, err, l.today)
	}
	if _, locked, err := l.book.LockedThrough(ctx, tx); err != nil || locked {
		t.Errorf("LockedThrough: locked = %v, err = %v; want false, nil", locked, err)
	}
	if a, err := l.book.AccountFor(ctx, tx, spec); err != nil || a.ID != student {
		t.Errorf("AccountFor = %v, %v; want %v", a.ID, err, student)
	}
	if v, err := l.book.JournalBySource(ctx, tx, j.Source, j.SourceRef); err != nil || v.ID != id {
		t.Errorf("JournalBySource = %v, %v; want %v", v.ID, err, id)
	}
}

// FR-013: Post spends one lock budget and hands the caller's lock_timeout back.
func TestLedgerPostRestoresLockTimeout(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	var after, statement string
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '7s'; SET LOCAL statement_timeout = '9s'`); err != nil {
			return err
		}
		if _, err := l.book.Post(ctx, tx, l.deposit(cash, student, 1_000)); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT current_setting('lock_timeout'), current_setting('statement_timeout')`).
			Scan(&after, &statement)
	}); err != nil {
		t.Fatal(err)
	}
	if after != "7s" || statement != "9s" {
		t.Errorf("lock_timeout, statement_timeout after Post = %q, %q; want 7s, 9s", after, statement)
	}
}

// hold locks one account row FOR NO KEY UPDATE in its own transaction until
// release is closed. It returns once the lock is held.
func (l *ledgerDB) hold(t *testing.T, unit value.ID, id ledger.AccountID, release <-chan struct{}, wg *sync.WaitGroup) {
	t.Helper()
	ctx := tenancy.With(context.Background(), tenancy.Scope{Subject: "test", Unit: unit, Write: true})
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM ledger_account WHERE id = $1 FOR NO KEY UPDATE`, id); err != nil {
		t.Fatal(err)
	}
	wg.Go(func() {
		<-release
		_ = tx.Rollback(context.Background())
	})
}

// FR-013: the lock budget covers every row wait of one call together. Two
// accounts held one after the other for 3s and 7s make Post give up at about
// 5s in all, not 5s per row.
func TestLedgerPostLockBudgetSpansAllAccounts(t *testing.T) {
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
	_, err := l.post(t, unit, l.deposit(cash, student, 1_000))
	elapsed := time.Since(start)
	if !errors.Is(err, ledger.ErrBusy) {
		t.Fatalf("Post error = %v, want ErrBusy", err)
	}
	if elapsed < 4*time.Second || elapsed > 6*time.Second {
		t.Errorf("Post gave up after %s, want about 5s", elapsed.Round(time.Millisecond))
	}
}

// FR-013: the budget also covers a statement that waits more than once. The
// journal insert can wait on one uncommitted first post of its source ref and
// then on another; a trigger stands in for that with two advisory locks held
// for 3s and 7s, and Post still gives up at about 5s in all, not 3s + 5s.
func TestLedgerPostLockBudgetSpansOneStatement(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	ctx := context.Background()
	if _, err := l.owner.Exec(ctx, `
		CREATE FUNCTION finance.test_wait_twice() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF current_setting('test.wait', true) = 'on' THEN
				PERFORM pg_advisory_xact_lock(4242);
				PERFORM pg_advisory_xact_lock(4243);
			END IF;
			RETURN NEW;
		END $$;
		CREATE TRIGGER test_wait_twice BEFORE INSERT ON finance.ledger_journal
			FOR EACH ROW EXECUTE FUNCTION finance.test_wait_twice();`); err != nil {
		t.Fatal(err)
	}
	conn, err := l.owner.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(4242), pg_advisory_lock(4243)`); err != nil {
		t.Fatal(err)
	}
	released := make(chan struct{})
	time.AfterFunc(3*time.Second, func() {
		_, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock(4242)`)
		close(released)
	})
	defer func() {
		<-released
		_, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock_all()`)
	}()
	start := time.Now()
	err = l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('test.wait', 'on', true)`); err != nil {
			return err
		}
		_, err := l.book.Post(ctx, tx, l.deposit(cash, student, 1_000))
		return err
	})
	elapsed := time.Since(start)
	if !errors.Is(err, ledger.ErrBusy) {
		t.Fatalf("Post error = %v, want ErrBusy", err)
	}
	if elapsed < 4*time.Second || elapsed > 6500*time.Millisecond {
		t.Errorf("Post gave up after %s, want about 5s", elapsed.Round(time.Millisecond))
	}
}

// BR-007: a journal written straight to the table cannot land on a locked day either.
func TestLedgerJournalRefusedOnLockedDay(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	if err := l.lockThrough(t, unit, l.today); err != nil {
		t.Fatal(err)
	}
	var insertErr error
	_ = l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		_, insertErr = tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by)
			VALUES ($1, 'finance.teller_deposit', $2, $3, $4)`, value.NewID(), value.NewID(), l.today, value.NewID())
		return insertErr
	})
	// The INSERT itself must fail: a journal without postings would also fail at
	// commit with 23514, so the combined error would not prove the day check.
	var pg *pgconn.PgError
	if !errors.As(insertErr, &pg) || pg.Code != "23514" {
		t.Errorf("insert on a locked day: error = %v, want check_violation (23514)", insertErr)
	}
}

// BR-007: while a direct writer's journal is uncommitted, locking its day waits
// for it, so the day cannot be locked under a journal that then commits.
func TestLedgerDayLockWaitsForOpenJournal(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	// The period row already exists and is unlocked, so the day lock is a plain
	// UPDATE that only the journal trigger's FOR SHARE can make wait.
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO ledger_period DEFAULT VALUES`)
		return err
	}); err != nil {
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
	if _, err := tx.Exec(ctx, `INSERT INTO ledger_journal (id, source, source_ref, posted_on, recorded_by)
		VALUES ($1, 'finance.teller_deposit', $2, $3, $4)`, value.NewID(), value.NewID(), l.today, value.NewID()); err != nil {
		t.Fatal(err)
	}
	lockErr := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '500ms'`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE ledger_period SET locked_through = $1 WHERE unit_id = $2`, l.today, unit)
		return err
	})
	var pg *pgconn.PgError
	if !errors.As(lockErr, &pg) || pg.Code != "55P03" {
		t.Errorf("lock the day under an open journal: error = %v, want lock_not_available (55P03)", lockErr)
	}
}

// FR-013: a Post whose posting calendar is canceled still hands the transaction
// back with the caller's lock_timeout, not the shortened lock budget.
func TestLedgerPostRestoresLockTimeoutWhenCanceled(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	if err := l.lockThrough(t, unit, l.today); err != nil {
		t.Fatal(err)
	}
	book := ledger.NewBook(l.pool, l.clock)
	var cancel context.CancelFunc
	book.SetNextPostingDay(func(ctx context.Context, _ value.Date) (value.Date, error) {
		cancel()
		return value.Date{}, ctx.Err()
	})
	var after string
	_ = l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '1234ms'`); err != nil {
			t.Fatal(err)
		}
		postCtx, c := context.WithCancel(ctx)
		cancel = c
		if _, err := book.Post(postCtx, tx, l.deposit(cash, student, 1_000)); !errors.Is(err, context.Canceled) {
			t.Fatalf("Post with a canceled calendar: error = %v, want context.Canceled", err)
		}
		return tx.QueryRow(ctx, `SELECT current_setting('lock_timeout')`).Scan(&after)
	})
	if after != "1234ms" {
		t.Errorf("lock_timeout after a canceled Post = %q, want the caller's 1234ms", after)
	}
}

// FR-004: a retried Post returns its first journal even after the day is locked.
func TestLedgerPostReplaysAfterDayLock(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	j := l.deposit(cash, student, 1_000)
	first, err := l.post(t, unit, j)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.lockThrough(t, unit, l.today); err != nil {
		t.Fatal(err)
	}
	again, err := l.post(t, unit, j)
	if err != nil {
		t.Fatalf("replay after the lock: %v", err)
	}
	if again != first {
		t.Errorf("replay returned journal %v, want %v", again, first)
	}
}

func TestLedgerSavingsSources(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	for _, source := range []ledger.Source{"finance.interest", "finance.loan", "finance.fee", ledger.SourceHandover} {
		j := l.deposit(cash, student, 1000)
		j.Source = source
		if _, err := l.post(t, unit, j); !errors.Is(err, ledger.ErrInvalidJournal) {
			t.Errorf("source %s: got %v", source, err)
		}
	}
}
