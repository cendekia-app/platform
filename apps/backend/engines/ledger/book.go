package ledger

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Book is the engine bound to one module's pool (its schema) and clock. Every
// method that takes a pgx.Tx runs inside the caller's tenant-scoped transaction
// and leaves commit or rollback to the caller.
type Book struct {
	pool    *pgxpool.Pool
	clock   value.Clock
	nextDay NextPostingDay
}

// NewBook constructs a Book bound to pool and clock. Until SetNextPostingDay is
// called, the day after a lock is the next calendar day.
func NewBook(pool *pgxpool.Pool, clock value.Clock) *Book {
	return &Book{pool: pool, clock: clock, nextDay: nextCalendarDay}
}

// SetNextPostingDay installs the caller's posting calendar (0012 school week).
// f must return a day strictly after lockedThrough.
func (b *Book) SetNextPostingDay(f NextPostingDay) {
	if f == nil {
		f = nextCalendarDay
	}
	b.nextDay = f
}

func nextCalendarDay(_ context.Context, lockedThrough value.Date) (value.Date, error) {
	return lockedThrough.AddDays(1), nil
}

// lockBudget is FR-013's limit: one call waits at most this long for all of its
// locks together, then returns ErrBusy.
const lockBudget = 5 * time.Second

// locks spends one lockBudget across every lock wait of a call: before each
// wait, lock_timeout is set to what is left. It measures elapsed time, not
// business time, so it reads the monotonic clock and not the Book's value.Clock.
type locks struct {
	deadline       time.Time
	prior          string // the caller's lock_timeout
	priorStatement string // the caller's statement_timeout
}

// restoreTimeout bounds the restore of the caller's settings once Post is done,
// so a stalled connection cannot hold the caller after its context is canceled.
const restoreTimeout = 2 * time.Second

// startLocks remembers the caller's lock_timeout and gives the first wait the
// whole budget.
func startLocks(ctx context.Context, tx pgx.Tx) (*locks, error) {
	l := &locks{deadline: time.Now().Add(lockBudget)}
	err := tx.QueryRow(ctx, `SELECT current_setting('lock_timeout'), current_setting('statement_timeout'),
		set_config('lock_timeout', $1, true)`,
		strconv.FormatInt(lockBudget.Milliseconds(), 10)+"ms").Scan(&l.prior, &l.priorStatement, new(string))
	if err != nil {
		return nil, mapErr("lock budget", err)
	}
	return l, nil
}

// next gives the coming lock wait only the time left in the budget.
func (l *locks) next(ctx context.Context, tx pgx.Tx) error {
	left := time.Until(l.deadline).Milliseconds()
	if left <= 0 {
		return ErrBusy
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('lock_timeout', $1, true)`, strconv.FormatInt(left, 10)+"ms"); err != nil {
		return mapErr("lock budget", err)
	}
	return nil
}

// last bounds the final write, the journal insert included, by the time left in
// the budget. lock_timeout applies to each lock wait separately, and an insert
// can wait on one uncommitted first post of its source ref and then on another,
// so statement_timeout caps the whole statement as well.
func (l *locks) last(ctx context.Context, tx pgx.Tx) error {
	left := time.Until(l.deadline).Milliseconds()
	if left <= 0 {
		return ErrBusy
	}
	ms := strconv.FormatInt(left, 10) + "ms"
	if _, err := tx.Exec(ctx, `SELECT set_config('lock_timeout', $1, true), set_config('statement_timeout', $1, true)`, ms); err != nil {
		return mapErr("lock budget", err)
	}
	return nil
}

// done restores the caller's lock_timeout and statement_timeout for the rest
// of its transaction and returns err, or the restore's own error when err is
// nil. The restore ignores ctx's cancellation (it only sets local values), so
// a canceled call still hands the transaction back with the caller's settings,
// but it has its own short deadline. After a failed statement the transaction
// is aborted and the restore fails too; err wins.
func (l *locks) done(ctx context.Context, tx pgx.Tx, err error) error {
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), restoreTimeout)
	defer cancel()
	_, rerr := tx.Exec(rctx, `SELECT set_config('lock_timeout', $1, true), set_config('statement_timeout', $2, true)`,
		l.prior, l.priorStatement)
	if err == nil && rerr != nil {
		return mapErr("lock budget", rerr)
	}
	return err
}

// unitOf returns the unit the caller's scope acts on. Reads bind it as a
// parameter because a read-only scope leaves tenancy.current_unit() NULL;
// row-level security still applies.
func unitOf(ctx context.Context) (value.ID, error) {
	s, ok := tenancy.From(ctx)
	if !ok {
		return value.ID{}, fmt.Errorf("ledger: %w", db.ErrNoUnit)
	}
	return s.Unit, nil
}

// EnsureAccount opens or finds the account for s inside the caller's scoped transaction (FR-018, FR-019).
func (b *Book) EnsureAccount(ctx context.Context, tx pgx.Tx, s AccountSpec) (AccountID, error) {
	if !s.Valid() {
		return AccountID{}, ErrInvalidAccount
	}
	var id AccountID
	err := tx.QueryRow(ctx, `
		INSERT INTO ledger_account (id, kind, holder_kind, holder_id, normal_side, allow_negative)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (unit_id, kind, holder_kind, holder_id) DO NOTHING
		RETURNING id`,
		value.NewID(), string(s.Kind), string(s.Holder), nullID(s.HolderID), string(s.Kind.NormalSide()), s.Kind.AllowsNegative(),
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return AccountID{}, mapErr("ensure account", err)
	}
	a, err := b.AccountFor(ctx, tx, s)
	if err != nil {
		return AccountID{}, err
	}
	return a.ID, nil
}

// CloseAccount closes a zero-balance account inside the caller's scoped transaction (FR-020).
// Closing an account that is already closed succeeds and changes nothing.
func (b *Book) CloseAccount(ctx context.Context, tx pgx.Tx, id AccountID) error {
	l, err := startLocks(ctx, tx)
	if err != nil {
		return err
	}
	return l.done(ctx, tx, b.closeAccount(ctx, tx, id))
}

func (b *Book) closeAccount(ctx context.Context, tx pgx.Tx, id AccountID) error {
	var (
		status  string
		balance int64
	)
	err := tx.QueryRow(ctx, `
		SELECT status, balance FROM ledger_account
		WHERE unit_id = tenancy.current_unit() AND id = $1
		FOR NO KEY UPDATE`, id).Scan(&status, &balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrAccountNotFound
	}
	if err != nil {
		return mapErr("close account", err)
	}
	if AccountStatus(status) == AccountClosed {
		return nil
	}
	if balance != 0 {
		return ErrBalanceNotZero
	}
	if _, err := tx.Exec(ctx, `
		UPDATE ledger_account SET status = 'closed', closed_at = $2
		WHERE unit_id = tenancy.current_unit() AND id = $1`, id, b.clock.Now()); err != nil {
		return mapErr("close account", err)
	}
	return nil
}

// ReopenAccount opens a closed account again inside the caller's scoped transaction, because the reason it was closed was
// taken back. An open account stays as it is.
func (b *Book) ReopenAccount(ctx context.Context, tx pgx.Tx, id AccountID) error {
	tag, err := tx.Exec(ctx, `
		UPDATE ledger_account SET status = 'open', closed_at = NULL
		WHERE unit_id = tenancy.current_unit() AND id = $1`, id)
	if err != nil {
		return mapErr("reopen account", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrAccountNotFound
	}
	return nil
}

// Post writes a balanced journal and updates touched account balances inside tx
// (FR-001 to FR-004, FR-008, FR-012, FR-013). On any error it has written
// nothing the caller's commit could keep: either no statement ran, or the
// failed statement aborted the transaction.
func (b *Book) Post(ctx context.Context, tx pgx.Tx, j Journal) (JournalID, error) {
	if err := Validate(j); err != nil {
		return JournalID{}, err
	}
	if !validFields(j) {
		return JournalID{}, ErrInvalidJournal
	}
	l, err := startLocks(ctx, tx)
	if err != nil {
		return JournalID{}, err
	}
	id, err := b.post(ctx, tx, j, l)
	if err = l.done(ctx, tx, err); err != nil {
		// A canceled statement reads as a timeout; the caller's cancellation wins.
		if errors.Is(err, ErrBusy) && ctx.Err() != nil {
			return JournalID{}, ctx.Err()
		}
		return JournalID{}, err
	}
	return id, nil
}

func (b *Book) post(ctx context.Context, tx pgx.Tx, j Journal, l *locks) (JournalID, error) {
	lockedThrough, locked, err := b.sharePeriod(ctx, tx, l)
	if err != nil {
		return JournalID{}, err
	}
	// A replay returns the journal it first posted even once its day is locked.
	if id, found, err := b.existing(ctx, tx, j); found || err != nil {
		return id, err
	}
	open, err := b.openDay(ctx, lockedThrough, locked)
	if err != nil {
		return JournalID{}, err
	}
	if err := checkDay(j.On, lockedThrough, locked, open); err != nil {
		return JournalID{}, err
	}
	states, err := lockAccounts(ctx, tx, l, j.Postings)
	if err != nil {
		return JournalID{}, err
	}
	// A concurrent first post of the same source ref may have committed while
	// this transaction waited for the account locks; READ COMMITTED sees it now.
	if id, found, err := b.existing(ctx, tx, j); found || err != nil {
		return id, err
	}
	if !allowedAccounts(j.Source, states) {
		return JournalID{}, ErrInvalidJournal
	}
	after, err := apply(states, j.Postings)
	if err != nil {
		return JournalID{}, err
	}
	// The journal insert can wait on concurrent first posts of the same source ref.
	if err := l.last(ctx, tx); err != nil {
		return JournalID{}, err
	}
	return write(ctx, tx, j, states, after, nil)
}

// sharePeriod ensures the unit's period row and reads it FOR SHARE, so a daily
// close (FOR UPDATE) waits for this posting and the other way round (FR-009).
func (b *Book) sharePeriod(ctx context.Context, tx pgx.Tx, l *locks) (value.Date, bool, error) {
	if _, err := tx.Exec(ctx, `INSERT INTO ledger_period DEFAULT VALUES ON CONFLICT (unit_id) DO NOTHING`); err != nil {
		return value.Date{}, false, mapErr("period", err)
	}
	if err := l.next(ctx, tx); err != nil {
		return value.Date{}, false, err
	}
	return readPeriod(ctx, tx, " FOR SHARE")
}

func readPeriod(ctx context.Context, tx pgx.Tx, lock string) (value.Date, bool, error) {
	unit, err := unitOf(ctx)
	if err != nil {
		return value.Date{}, false, err
	}
	var d *value.Date
	err = tx.QueryRow(ctx, `SELECT locked_through FROM ledger_period WHERE unit_id = $1`+lock, unit).Scan(&d)
	if errors.Is(err, pgx.ErrNoRows) {
		return value.Date{}, false, nil
	}
	if err != nil {
		return value.Date{}, false, mapErr("period", err)
	}
	if d == nil {
		return value.Date{}, false, nil
	}
	return *d, true, nil
}

func (b *Book) openDay(ctx context.Context, lockedThrough value.Date, locked bool) (value.Date, error) {
	today := value.Today(b.clock)
	if !locked || today.After(lockedThrough) {
		return today, nil
	}
	next, err := b.nextDay(ctx, lockedThrough)
	if err != nil {
		return value.Date{}, fmt.Errorf("ledger: next posting day: %w", err)
	}
	if !next.After(lockedThrough) {
		return value.Date{}, fmt.Errorf("ledger: next posting day %s is not after %s", next, lockedThrough)
	}
	return openDay(today, lockedThrough, locked, next), nil
}

// existing applies FR-004: an identical replay returns the first journal's ID.
func (b *Book) existing(ctx context.Context, tx pgx.Tx, j Journal) (JournalID, bool, error) {
	var id JournalID
	err := tx.QueryRow(ctx, `
		SELECT id FROM ledger_journal
		WHERE unit_id = tenancy.current_unit() AND source = $1 AND source_ref = $2`,
		string(j.Source), j.SourceRef).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return JournalID{}, false, nil
	}
	if err != nil {
		return JournalID{}, false, mapErr("post", err)
	}
	prior, err := postingsOf(ctx, tx, id)
	if err != nil {
		return JournalID{}, false, err
	}
	if !samePostings(prior, j.Postings) {
		return JournalID{}, true, ErrSourceConflict
	}
	return id, true, nil
}

func postingsOf(ctx context.Context, tx pgx.Tx, id JournalID) ([]Posting, error) {
	rows, err := tx.Query(ctx, `SELECT account_id, amount FROM ledger_posting WHERE journal_id = $1 ORDER BY line`, id)
	if err != nil {
		return nil, mapErr("postings", err)
	}
	ps, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Posting, error) {
		var p Posting
		var amt int64
		if err := r.Scan(&p.Account, &amt); err != nil {
			return Posting{}, fmt.Errorf("scan posting: %w", err)
		}
		if _, err := ExactSum(0, value.Rupiah(amt)); err != nil {
			return Posting{}, err
		}
		p.Amount = value.Rupiah(amt)
		return p, nil
	})
	if err != nil {
		return nil, mapErr("postings", err)
	}
	return ps, nil
}

// lockAccounts takes the journal's account rows FOR NO KEY UPDATE one at a
// time in ascending id order, so two posts never wait on each other in a cycle,
// and gives each row wait only what is left of the call's lock budget (FR-013).
// FOR NO KEY UPDATE, unlike FOR UPDATE, does not block the key-share locks that
// foreign keys to an account take. Accounts of another unit are invisible and so
// not found.
func lockAccounts(ctx context.Context, tx pgx.Tx, l *locks, ps []Posting) (map[AccountID]accountState, error) {
	ids := make([]AccountID, 0, len(ps))
	for _, p := range ps {
		ids = append(ids, p.Account)
	}
	slices.SortFunc(ids, func(a, b AccountID) int { return bytes.Compare(a[:], b[:]) })
	ids = slices.Compact(ids)
	states := make(map[AccountID]accountState, len(ids))
	for _, id := range ids {
		if err := l.next(ctx, tx); err != nil {
			return nil, err
		}
		var (
			s       accountState
			kind    string
			status  string
			balance int64
		)
		err := tx.QueryRow(ctx, `
			SELECT id, kind, status, balance, last_posting_id FROM ledger_account
			WHERE unit_id = tenancy.current_unit() AND id = $1
			FOR NO KEY UPDATE`, id).Scan(&s.ID, &kind, &status, &balance, &s.Last)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, mapErr("lock accounts", err)
		}
		s.Kind, s.Closed, s.Balance = Kind(kind), AccountStatus(status) == AccountClosed, value.Rupiah(balance)
		states[s.ID] = s
	}
	return states, nil
}

// reversal is what a reversing journal records beyond a journal (FR-005).
type reversal struct {
	of       JournalID
	reason   string
	approval Approval
}

// write inserts the journal, its postings and the new balances as one batch.
func write(ctx context.Context, tx pgx.Tx, j Journal, states map[AccountID]accountState, after []value.Rupiah,
	rev *reversal) (JournalID, error) {
	batch := &pgx.Batch{}
	id, _ := queueJournal(batch, j, states, after, rev)
	if err := writeErr(tx.SendBatch(ctx, batch).Close(), rev); err != nil {
		return JournalID{}, err
	}
	return id, nil
}

// queueJournal adds the statements that write one journal and returns its id and its postings' ids.
func queueJournal(batch *pgx.Batch, j Journal, states map[AccountID]accountState, after []value.Rupiah, rev *reversal) (JournalID, []value.ID) {
	id := value.NewID()
	n := len(j.Postings)
	pids := make([]value.ID, n)
	lines := make([]int32, n)
	accs := make([]AccountID, n)
	amts := make([]int64, n)
	bals := make([]int64, n)
	prevs := make([]pgtype.UUID, n)
	for i, p := range j.Postings {
		pids[i], lines[i], accs[i], amts[i], bals[i] = value.NewID(), int32(i+1), p.Account, int64(p.Amount), int64(after[i])
		prevs[i] = states[p.Account].Last
	}
	var revOf, corr, req, appr any
	var reason any
	if rev != nil {
		revOf, reason = rev.of, rev.reason
		corr, req, appr = rev.approval.CorrectionID, rev.approval.RequestedBy, rev.approval.ApprovedBy
	}
	batch.Queue(`
		INSERT INTO ledger_journal (id, source, source_ref, posted_on, memo, recorded_by,
			reversal_of, reason, correction_id, requested_by, approved_by)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8, $9, $10, $11)`,
		id, string(j.Source), j.SourceRef, j.On, j.Memo, j.RecordedBy, revOf, reason, corr, req, appr)
	batch.Queue(`
		INSERT INTO ledger_posting (id, journal_id, line, account_id, amount, posted_on, balance_after, prev_posting_id)
		SELECT u.id, $2, u.line, u.account_id, u.amount, $3, u.balance_after, u.prev_posting_id
		FROM unnest($1::uuid[], $4::smallint[], $5::uuid[], $6::bigint[], $7::bigint[], $8::uuid[])
			AS u(id, line, account_id, amount, balance_after, prev_posting_id)`,
		pids, id, j.On, lines, accs, amts, bals, prevs)
	batch.Queue(`
		UPDATE ledger_account a SET balance = u.balance, last_posting_id = u.posting_id
		FROM unnest($1::uuid[], $2::bigint[], $3::uuid[]) AS u(id, balance, posting_id)
		WHERE a.unit_id = tenancy.current_unit() AND a.id = u.id`,
		accs, bals, pids)
	return id, pids
}

// writeErr names what a failed write of a journal means to the caller.
func writeErr(err error, rev *reversal) error {
	if err == nil {
		return nil
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		switch {
		case rev != nil:
			return ErrAlreadyReversed
		case pg.ConstraintName == "ledger_journal_unit_id_source_source_ref_key":
			return ErrSourceConflict
		}
	}
	return mapErr("post", err)
}

// OpenDay returns the earliest day open for posting inside tx (BR-007).
func (b *Book) OpenDay(ctx context.Context, tx pgx.Tx) (value.Date, error) {
	lockedThrough, locked, err := readPeriod(ctx, tx, "")
	if err != nil {
		return value.Date{}, err
	}
	return b.openDay(ctx, lockedThrough, locked)
}

// OpenDayShared is OpenDay that also holds the period row FOR SHARE until tx
// ends. A daily close waits for the transaction, so it cannot lock the day
// between choosing the posting day and posting on it (FR-018, BR-006).
func (b *Book) OpenDayShared(ctx context.Context, tx pgx.Tx) (value.Date, error) {
	l, err := startLocks(ctx, tx)
	if err != nil {
		return value.Date{}, err
	}
	lockedThrough, locked, err := b.sharePeriod(ctx, tx, l)
	if err = l.done(ctx, tx, err); err != nil {
		return value.Date{}, err
	}
	return b.openDay(ctx, lockedThrough, locked)
}

// LockedThrough returns the unit's locked-through day, or false if never locked.
func (b *Book) LockedThrough(ctx context.Context, tx pgx.Tx) (value.Date, bool, error) {
	return readPeriod(ctx, tx, "")
}

const accountColumns = `id, kind, holder_kind, holder_id, balance, status, opened_at, closed_at`

// Account returns the account identified by id inside tx.
func (b *Book) Account(ctx context.Context, tx pgx.Tx, id AccountID) (Account, error) {
	return scanAccount(tx.QueryRow(ctx, `SELECT `+accountColumns+` FROM ledger_account WHERE id = $1`, id))
}

// AccountFor returns the account matching s inside tx.
func (b *Book) AccountFor(ctx context.Context, tx pgx.Tx, s AccountSpec) (Account, error) {
	if !s.Valid() {
		return Account{}, ErrInvalidAccount
	}
	unit, err := unitOf(ctx)
	if err != nil {
		return Account{}, err
	}
	return scanAccount(tx.QueryRow(ctx, `
		SELECT `+accountColumns+` FROM ledger_account
		WHERE unit_id = $4 AND kind = $1 AND holder_kind = $2
			AND holder_id IS NOT DISTINCT FROM $3`,
		string(s.Kind), string(s.Holder), nullID(s.HolderID), unit))
}

func scanAccount(row pgx.Row) (Account, error) {
	var (
		a                    Account
		kind, holder, status string
		holderID             *value.ID
		balance              int64
		closedAt             *time.Time
	)
	err := row.Scan(&a.ID, &kind, &holder, &holderID, &balance, &status, &a.OpenedAt, &closedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, mapErr("account", err)
	}
	if _, err := ExactSum(0, value.Rupiah(balance)); err != nil {
		return Account{}, err
	}
	a.Kind, a.Holder, a.Status, a.Balance = Kind(kind), HolderKind(holder), AccountStatus(status), value.Rupiah(balance)
	if holderID != nil {
		a.HolderID = *holderID
	}
	if closedAt != nil {
		a.ClosedAt = *closedAt
	}
	return a, nil
}

const journalColumns = `j.id, j.source, j.source_ref, j.posted_on, coalesce(j.memo, ''), j.recorded_by, j.recorded_at,
	j.reversal_of, coalesce(j.reason, ''), j.correction_id, j.requested_by, j.approved_by,
	(SELECT r.id FROM ledger_journal r WHERE r.unit_id = j.unit_id AND r.reversal_of = j.id)`

// Journal returns the journal view for id inside tx.
func (b *Book) Journal(ctx context.Context, tx pgx.Tx, id JournalID) (JournalView, error) {
	return journalView(ctx, tx, tx.QueryRow(ctx, `SELECT `+journalColumns+` FROM ledger_journal j WHERE j.id = $1`, id))
}

// JournalBySource returns the journal view for (src, ref) inside tx.
func (b *Book) JournalBySource(ctx context.Context, tx pgx.Tx, src Source, ref value.ID) (JournalView, error) {
	unit, err := unitOf(ctx)
	if err != nil {
		return JournalView{}, err
	}
	return journalView(ctx, tx, tx.QueryRow(ctx, `
		SELECT `+journalColumns+` FROM ledger_journal j
		WHERE j.unit_id = $3 AND j.source = $1 AND j.source_ref = $2`, string(src), ref, unit))
}

func journalView(ctx context.Context, tx pgx.Tx, row pgx.Row) (JournalView, error) {
	var (
		v                                       JournalView
		src                                     string
		reversalOf, corr, req, appr, reversedBy *value.ID
	)
	err := row.Scan(&v.ID, &src, &v.SourceRef, &v.On, &v.Memo, &v.RecordedBy, &v.RecordedAt,
		&reversalOf, &v.Reason, &corr, &req, &appr, &reversedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return JournalView{}, ErrJournalNotFound
	}
	if err != nil {
		return JournalView{}, mapErr("journal", err)
	}
	v.Source = Source(src)
	v.ReversalOf, v.ReversedBy = deref(reversalOf), deref(reversedBy)
	v.Approval = Approval{CorrectionID: deref(corr), RequestedBy: deref(req), ApprovedBy: deref(appr)}
	rows, err := tx.Query(ctx, `
		SELECT p.id, p.account_id, p.amount, p.balance_after, a.kind
		FROM ledger_posting p JOIN ledger_account a ON a.unit_id = p.unit_id AND a.id = p.account_id
		WHERE p.journal_id = $1 ORDER BY p.line`, v.ID)
	if err != nil {
		return JournalView{}, mapErr("journal", err)
	}
	v.Postings, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Movement, error) {
		var (
			m        Movement
			amt, bal int64
			kind     string
		)
		if err := r.Scan(&m.PostingID, &m.Account, &amt, &bal, &kind); err != nil {
			return Movement{}, fmt.Errorf("scan movement: %w", err)
		}
		m.JournalID, m.Source, m.SourceRef, m.On, m.RecordedAt, m.ReversalOf = v.ID, v.Source, v.SourceRef, v.On, v.RecordedAt, v.ReversalOf
		if _, err := ExactSum(0, value.Rupiah(amt)); err != nil {
			return Movement{}, err
		}
		if _, err := ExactSum(0, value.Rupiah(bal)); err != nil {
			return Movement{}, err
		}
		m.Change, m.BalanceAfter = change(Kind(kind), value.Rupiah(amt)), value.Rupiah(bal)
		return m, nil
	})
	if err != nil {
		return JournalView{}, mapErr("journal", err)
	}
	return v, nil
}

// Reverse writes a journal that negates id posting for posting, dated on the
// unit's open day, with the reason and approval (FR-005 to FR-008, BR-006).
// The requester is recorded as the journal's recorder.
func (b *Book) Reverse(ctx context.Context, tx pgx.Tx, id JournalID, reason string, on value.Date, a Approval) (JournalID, error) {
	if !validReversal(reason, a) {
		return JournalID{}, ErrInvalidApproval
	}
	l, err := startLocks(ctx, tx)
	if err != nil {
		return JournalID{}, err
	}
	rid, err := b.reverse(ctx, tx, id, reason, on, a, l)
	if err = l.done(ctx, tx, err); err != nil {
		return JournalID{}, err
	}
	return rid, nil
}

func (b *Book) reverse(ctx context.Context, tx pgx.Tx, id JournalID, reason string, on value.Date, a Approval, l *locks) (JournalID, error) {
	lockedThrough, locked, err := b.sharePeriod(ctx, tx, l)
	if err != nil {
		return JournalID{}, err
	}
	open, err := b.openDay(ctx, lockedThrough, locked)
	if err != nil {
		return JournalID{}, err
	}
	if err := checkDay(on, lockedThrough, locked, open); err != nil {
		return JournalID{}, err
	}
	if on != open {
		return JournalID{}, ErrDateOutOfRange
	}
	var (
		reversalOf *value.ID
		postedOn   value.Date
	)
	err = tx.QueryRow(ctx, `SELECT reversal_of, posted_on FROM ledger_journal WHERE unit_id = tenancy.current_unit() AND id = $1`,
		id).Scan(&reversalOf, &postedOn)
	if errors.Is(err, pgx.ErrNoRows) {
		return JournalID{}, ErrJournalNotFound
	}
	if err != nil {
		return JournalID{}, mapErr("reverse", err)
	}
	if reversalOf != nil {
		return JournalID{}, ErrReversalOfReversal
	}
	// A reversal never lands before its original, so no as-of balance shows the
	// subtraction without the posting it undoes.
	if on.Before(postedOn) {
		return JournalID{}, ErrDateOutOfRange
	}
	original, err := postingsOf(ctx, tx, id)
	if err != nil {
		return JournalID{}, err
	}
	postings := negate(original)
	states, err := lockAccounts(ctx, tx, l, postings)
	if err != nil {
		return JournalID{}, err
	}
	// Checked under the account locks, so two reversals of one journal serialise.
	var prior JournalID
	err = tx.QueryRow(ctx, `SELECT id FROM ledger_journal WHERE unit_id = tenancy.current_unit() AND reversal_of = $1`, id).Scan(&prior)
	if err == nil {
		return JournalID{}, ErrAlreadyReversed
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return JournalID{}, mapErr("reverse", err)
	}
	after, err := apply(states, postings)
	if err != nil {
		return JournalID{}, err
	}
	// The journal insert can wait on concurrent reversals of the same journal.
	if err := l.last(ctx, tx); err != nil {
		return JournalID{}, err
	}
	j := Journal{Source: SourceReversal, SourceRef: id, On: on, RecordedBy: a.RequestedBy, Postings: postings}
	return write(ctx, tx, j, states, after, &reversal{of: id, reason: reason, approval: a})
}

// LockThrough locks postings on or before day (FR-009). It waits for postings
// in flight, which hold the period row FOR SHARE, and refuses a day before the
// current lock or after today with ErrDateOutOfRange. Locking the same day
// again changes nothing.
func (b *Book) LockThrough(ctx context.Context, tx pgx.Tx, day value.Date) error {
	if day.IsZero() || day.After(value.Today(b.clock)) {
		return ErrDateOutOfRange
	}
	l, err := startLocks(ctx, tx)
	if err != nil {
		return err
	}
	return l.done(ctx, tx, lockThrough(ctx, tx, day, b.clock.Now(), l))
}

func lockThrough(ctx context.Context, tx pgx.Tx, day value.Date, now time.Time, l *locks) error {
	if _, err := tx.Exec(ctx, `INSERT INTO ledger_period DEFAULT VALUES ON CONFLICT (unit_id) DO NOTHING`); err != nil {
		return mapErr("lock through", err)
	}
	if err := l.next(ctx, tx); err != nil {
		return err
	}
	lockedThrough, locked, err := readPeriod(ctx, tx, " FOR UPDATE")
	if err != nil {
		return err
	}
	if locked && day.Before(lockedThrough) {
		return ErrDateOutOfRange
	}
	if locked && day == lockedThrough {
		return nil
	}
	if _, err := tx.Exec(ctx, `
		UPDATE ledger_period SET locked_through = $1, updated_at = $2
		WHERE unit_id = tenancy.current_unit()`, day, now); err != nil {
		return mapErr("lock through", err)
	}
	return nil
}

func nullID(id value.ID) any {
	if id == (value.ID{}) {
		return nil
	}
	return id
}

func deref(id *value.ID) value.ID {
	if id == nil {
		return value.ID{}
	}
	return *id
}

// mapErr turns lock waits, serialization failures and deadlocks into ErrBusy
// (FR-013) and wraps anything else with the operation that failed.
func mapErr(op string, err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "22003":
			return ErrAmountOutOfRange
		case "55P03", "57014", "40001", "40P01": // 57014: the budget's statement_timeout
			return ErrBusy
		}
	}
	return fmt.Errorf("ledger: %s: %w", op, err)
}
