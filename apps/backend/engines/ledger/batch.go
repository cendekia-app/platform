package ledger

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PostAll posts many new journals in the order given, by the same rules as Post and in the same transaction, with a fixed
// number of trips to the database. All of them are written or none. It is for first posts only: a journal whose source ref is
// posted already is ErrSourceConflict, even when it is identical, so a caller that may replay uses Post.
func (b *Book) PostAll(ctx context.Context, tx pgx.Tx, js []Journal) ([]JournalID, error) {
	if len(js) == 0 {
		return nil, nil
	}
	for _, j := range js {
		if err := Validate(j); err != nil {
			return nil, err
		}
		if !validFields(j) {
			return nil, ErrInvalidJournal
		}
	}
	l, err := startLocks(ctx, tx)
	if err != nil {
		return nil, err
	}
	ids, err := b.postAll(ctx, tx, js, l)
	if err = l.done(ctx, tx, err); err != nil {
		if errors.Is(err, ErrBusy) && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	return ids, nil
}

func (b *Book) postAll(ctx context.Context, tx pgx.Tx, js []Journal, l *locks) ([]JournalID, error) {
	lockedThrough, locked, err := b.sharePeriod(ctx, tx, l)
	if err != nil {
		return nil, err
	}
	open, err := b.openDay(ctx, lockedThrough, locked)
	if err != nil {
		return nil, err
	}
	for _, j := range js {
		if err := checkDay(j.On, lockedThrough, locked, open); err != nil {
			return nil, err
		}
	}
	// One statement takes every account lock, so the budget has to cap the statement and not each wait.
	if err := l.last(ctx, tx); err != nil {
		return nil, err
	}
	states, err := lockAllAccounts(ctx, tx, js)
	if err != nil {
		return nil, err
	}
	if err := refusePosted(ctx, tx, js); err != nil {
		return nil, err
	}
	if err := l.last(ctx, tx); err != nil {
		return nil, err
	}
	ids := make([]JournalID, len(js))
	var rows postingRows
	for i, j := range js {
		touched := touchedStates(states, j.Postings)
		if !allowedAccounts(j.Source, touched) {
			return nil, ErrInvalidJournal
		}
		after, err := apply(touched, j.Postings)
		if err != nil {
			return nil, err
		}
		ids[i] = value.NewID()
		rows.add(ids[i], j, after, states)
	}
	batch := &pgx.Batch{}
	queueHeaders(batch, ids, js)
	rows.queue(batch)
	queueTips(batch, states)
	return ids, writeErr(tx.SendBatch(ctx, batch).Close(), nil)
}

// Each posting keeps its own predecessor and balance, even when several journals touch one account.
type postingRows struct {
	ids, journals, accounts []value.ID
	lines                   []int32
	amounts, balances       []int64
	days                    []value.Date
	previous                []pgtype.UUID
}

func (r *postingRows) add(id JournalID, j Journal, after []value.Rupiah, states map[AccountID]accountState) {
	for i, p := range j.Postings {
		s := states[p.Account]
		posting := value.NewID()
		r.ids = append(r.ids, posting)
		r.journals = append(r.journals, id)
		r.lines = append(r.lines, int32(i+1))
		r.accounts = append(r.accounts, p.Account)
		r.amounts = append(r.amounts, int64(p.Amount))
		r.days = append(r.days, j.On)
		r.balances = append(r.balances, int64(after[i]))
		r.previous = append(r.previous, s.Last)
		s.Balance, s.Last = after[i], pgtype.UUID{Bytes: posting, Valid: true}
		states[p.Account] = s
	}
}

func queueHeaders(b *pgx.Batch, ids []JournalID, js []Journal) {
	sources, memos := make([]string, len(js)), make([]string, len(js))
	refs, staff := make([]value.ID, len(js)), make([]value.ID, len(js))
	days := make([]value.Date, len(js))
	for i, j := range js {
		sources[i], refs[i], days[i], memos[i], staff[i] = string(j.Source), j.SourceRef, j.On, j.Memo, j.RecordedBy
	}
	b.Queue(`INSERT INTO ledger_journal (id, source, source_ref, posted_on, memo, recorded_by)
		SELECT id, source, ref, day, NULLIF(memo, ''), actor
		FROM unnest($1::uuid[], $2::text[], $3::uuid[], $4::date[], $5::text[], $6::uuid[])
			AS u(id, source, ref, day, memo, actor)`, ids, sources, refs, days, memos, staff)
}

func (r *postingRows) queue(b *pgx.Batch) {
	b.Queue(`INSERT INTO ledger_posting (id, journal_id, line, account_id, amount, posted_on, balance_after, prev_posting_id)
		SELECT * FROM unnest($1::uuid[], $2::uuid[], $3::smallint[], $4::uuid[], $5::bigint[], $6::date[], $7::bigint[], $8::uuid[])`,
		r.ids, r.journals, r.lines, r.accounts, r.amounts, r.days, r.balances, r.previous)
}

// lockAllAccounts already holds every row in id order. Update each once to its last posting.
func queueTips(b *pgx.Batch, states map[AccountID]accountState) {
	ids := make([]AccountID, 0, len(states))
	balances := make([]int64, 0, len(states))
	tips := make([]pgtype.UUID, 0, len(states))
	for id, s := range states {
		ids = append(ids, id)
		balances = append(balances, int64(s.Balance))
		tips = append(tips, s.Last)
	}
	b.Queue(`UPDATE ledger_account a SET balance = u.balance, last_posting_id = u.posting_id
		FROM unnest($1::uuid[], $2::bigint[], $3::uuid[]) AS u(id, balance, posting_id)
		WHERE a.unit_id = tenancy.current_unit() AND a.id = u.id`, ids, balances, tips)
}

// touchedStates keeps the accounts of one journal, because the source rules look at the whole set they are given.
func touchedStates(states map[AccountID]accountState, ps []Posting) map[AccountID]accountState {
	out := make(map[AccountID]accountState, len(ps))
	for _, p := range ps {
		if s, ok := states[p.Account]; ok {
			out[p.Account] = s
		}
	}
	return out
}

// lockAllAccounts is lockAccounts for many journals. The rows are locked in ascending id order, the order Post uses.
func lockAllAccounts(ctx context.Context, tx pgx.Tx, js []Journal) (map[AccountID]accountState, error) {
	var ids []AccountID
	for _, j := range js {
		for _, p := range j.Postings {
			ids = append(ids, p.Account)
		}
	}
	slices.SortFunc(ids, func(a, b AccountID) int { return bytes.Compare(a[:], b[:]) })
	rows, err := tx.Query(ctx, `
		SELECT id, kind, status, balance, last_posting_id FROM ledger_account
		WHERE unit_id = tenancy.current_unit() AND id = ANY($1)
		ORDER BY id FOR NO KEY UPDATE`, slices.Compact(ids))
	if err != nil {
		return nil, mapErr("lock accounts", err)
	}
	states := make(map[AccountID]accountState, len(ids))
	var (
		s            accountState
		kind, status string
		balance      int64
	)
	_, err = pgx.ForEachRow(rows, []any{&s.ID, &kind, &status, &balance, &s.Last}, func() error {
		s.Kind, s.Closed, s.Balance = Kind(kind), AccountStatus(status) == AccountClosed, value.Rupiah(balance)
		states[s.ID] = s
		return nil
	})
	if err != nil {
		return nil, mapErr("lock accounts", err)
	}
	return states, nil
}

func refusePosted(ctx context.Context, tx pgx.Tx, js []Journal) error {
	sources, refs := make([]string, len(js)), make([]value.ID, len(js))
	for i, j := range js {
		sources[i], refs[i] = string(j.Source), j.SourceRef
	}
	var posted bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM ledger_journal j JOIN unnest($1::text[], $2::uuid[]) AS n(source, ref)
		ON j.source = n.source AND j.source_ref = n.ref WHERE j.unit_id = tenancy.current_unit())`, sources, refs).Scan(&posted)
	if err != nil {
		return mapErr("post", err)
	}
	if posted {
		return ErrSourceConflict
	}
	return nil
}

// EnsureAccounts is EnsureAccount for one kind of account and many holders, in two trips. It returns the account of each holder.
func (b *Book) EnsureAccounts(ctx context.Context, tx pgx.Tx, kind Kind, holder HolderKind, holders []value.ID) (map[value.ID]AccountID, error) {
	holders = slices.Clone(holders)
	slices.SortFunc(holders, func(a, b value.ID) int { return bytes.Compare(a[:], b[:]) })
	holders = slices.Compact(holders)
	ids := make([]value.ID, len(holders))
	for i, h := range holders {
		if h == (value.ID{}) || !(AccountSpec{Kind: kind, Holder: holder, HolderID: h}).Valid() {
			return nil, ErrInvalidAccount
		}
		ids[i] = value.NewID()
	}
	out := make(map[value.ID]AccountID, len(holders))
	if len(holders) == 0 {
		return out, nil
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO ledger_account (id, kind, holder_kind, holder_id, normal_side, allow_negative)
		SELECT n.id, $3, $4, n.holder, $5, $6 FROM unnest($1::uuid[], $2::uuid[]) AS n(id, holder) ORDER BY n.holder
		ON CONFLICT (unit_id, kind, holder_kind, holder_id) DO NOTHING`,
		ids, holders, string(kind), string(holder), string(kind.NormalSide()), kind.AllowsNegative()); err != nil {
		return nil, mapErr("ensure accounts", err)
	}
	rows, err := tx.Query(ctx, `SELECT holder_id, id FROM ledger_account
		WHERE unit_id = tenancy.current_unit() AND kind = $1 AND holder_kind = $2 AND holder_id = ANY($3)`,
		string(kind), string(holder), holders)
	if err != nil {
		return nil, mapErr("ensure accounts", err)
	}
	var h value.ID
	var id AccountID
	if _, err = pgx.ForEachRow(rows, []any{&h, &id}, func() error { out[h] = id; return nil }); err != nil {
		return nil, mapErr("ensure accounts", err)
	}
	if len(out) != len(holders) {
		return nil, fmt.Errorf("ledger: ensured %d of %d accounts: %w", len(out), len(holders), ErrAccountNotFound)
	}
	return out, nil
}
