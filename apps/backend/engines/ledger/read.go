package ledger

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	defaultPageLimit = 50
	maxPageLimit     = 200
	cursorVersion    = 1
	cursorLen        = 1 + 10 + 8 + 16 + 8
)

// cursor marks the last movement of a page: its sort key and a fingerprint of
// the account and day range, so a cursor reused with other filters is refused.
type cursor struct {
	On         value.Date
	RecordedAt time.Time
	PostingID  value.ID
	Filter     uint64
}

func filterPrint(id AccountID, from, to value.Date) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(id[:])
	_, _ = h.Write([]byte(from.String() + "|" + to.String()))
	return h.Sum64()
}

func (c cursor) encode() string {
	b := make([]byte, 0, cursorLen)
	b = append(b, cursorVersion)
	b = append(b, c.On.String()...)
	b = binary.BigEndian.AppendUint64(b, uint64(c.RecordedAt.UnixMicro()))
	b = append(b, c.PostingID[:]...)
	b = binary.BigEndian.AppendUint64(b, c.Filter)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeCursor(s string, filter uint64) (cursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(b) != cursorLen || b[0] != cursorVersion {
		return cursor{}, ErrInvalidCursor
	}
	on, err := value.ParseDate(string(b[1:11]))
	if err != nil {
		return cursor{}, ErrInvalidCursor
	}
	micros := binary.BigEndian.Uint64(b[11:19])
	if micros > math.MaxInt64 {
		return cursor{}, ErrInvalidCursor
	}
	c := cursor{
		On:         on,
		RecordedAt: time.UnixMicro(int64(micros)).UTC(),
		Filter:     binary.BigEndian.Uint64(b[35:43]),
	}
	copy(c.PostingID[:], b[19:35])
	if c.Filter != filter {
		return cursor{}, ErrInvalidCursor
	}
	return c, nil
}

// checkIssued refuses a cursor that does not mark a posting of the account.
// Every cursor the engine issues names the last posting of a page, so this
// accepts each of them and refuses a made-up position that would skip records
// or end the traversal early.
func checkIssued(ctx context.Context, tx pgx.Tx, id AccountID, c *cursor) error {
	if c == nil {
		return nil
	}
	var ok bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM ledger_posting
			WHERE id = $1 AND account_id = $2 AND posted_on = $3 AND created_at = $4)`,
		c.PostingID, id, c.On, c.RecordedAt).Scan(&ok); err != nil {
		return mapErr("movements", err)
	}
	if !ok {
		return ErrInvalidCursor
	}
	return nil
}

// pageLimit applies the Page default and bounds.
func pageLimit(p Page) (int32, error) {
	switch {
	case p.Limit == 0:
		return defaultPageLimit, nil
	case p.Limit < 0 || p.Limit > maxPageLimit:
		return 0, ErrInvalidCursor
	default:
		return p.Limit, nil
	}
}

// Movements returns one page of the account's postings dated from..to
// (inclusive; a zero day leaves that end open), newest first by posted day,
// recorded time and posting ID (FR-011). BalanceAfter is the running
// normal-side balance in that order, counting every earlier posting of the
// account, so it agrees with Balance on the posting's day.
func (b *Book) Movements(ctx context.Context, tx pgx.Tx, id AccountID, from, to value.Date, p Page) (MovementPage, error) {
	limit, err := pageLimit(p)
	if err != nil {
		return MovementPage{}, err
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return MovementPage{}, ErrInvalidCursor
	}
	filter := filterPrint(id, from, to)
	var after *cursor
	if p.Cursor != "" {
		c, err := decodeCursor(p.Cursor, filter)
		if err != nil {
			return MovementPage{}, err
		}
		after = &c
	}
	acct, err := b.Account(ctx, tx, id)
	if err != nil {
		return MovementPage{}, err
	}
	if err := checkIssued(ctx, tx, id, after); err != nil {
		return MovementPage{}, err
	}
	var (
		afterOn any
		afterAt any
		afterID any
	)
	if after != nil {
		afterOn, afterAt, afterID = after.On, after.RecordedAt, after.PostingID
	}
	rows, err := tx.Query(ctx, `
		WITH m AS (
			SELECT p.id, p.journal_id, p.posted_on, p.created_at, p.amount, j.source, j.source_ref, j.reversal_of,
				sum(p.amount) OVER (ORDER BY p.posted_on, p.created_at, p.id ROWS UNBOUNDED PRECEDING) AS running
			FROM ledger_posting p
			JOIN ledger_journal j ON j.unit_id = p.unit_id AND j.id = p.journal_id
			WHERE p.account_id = $1
		)
		SELECT id, journal_id, posted_on, created_at, amount, source, source_ref, reversal_of, running
		FROM m
		WHERE ($2::date IS NULL OR posted_on >= $2)
			AND ($3::date IS NULL OR posted_on <= $3)
			AND ($4::date IS NULL OR (posted_on, created_at, id) < ($4, $5::timestamptz, $6::uuid))
		ORDER BY posted_on DESC, created_at DESC, id DESC
		LIMIT $7`,
		id, nullDate(from), nullDate(to), afterOn, afterAt, afterID, limit+1)
	if err != nil {
		return MovementPage{}, mapErr("movements", err)
	}
	items, err := pgx.CollectRows(rows, scanMovement(id, acct.Kind))
	if err != nil {
		return MovementPage{}, mapErr("movements", err)
	}
	page := MovementPage{Items: items}
	if len(items) > int(limit) {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		page.NextCursor = cursor{On: last.On, RecordedAt: last.RecordedAt, PostingID: last.PostingID, Filter: filter}.encode()
	}
	return page, nil
}

// Balance returns the sum of the account's postings dated on or before on, on
// its normal side (FR-010). It opens its own read in ctx's tenant scope, so an
// account of another unit is not found.
func (b *Book) Balance(ctx context.Context, id AccountID, on value.Date) (value.Rupiah, error) {
	if on.IsZero() {
		return 0, ErrDateOutOfRange
	}
	var (
		kind  string
		total int64
		found bool
	)
	err := db.InTenantBatch(ctx, b.pool, func(batch *pgx.Batch) {
		batch.Queue(`
			SELECT a.kind, coalesce(sum(p.amount), 0)::bigint
			FROM ledger_account a
			LEFT JOIN ledger_posting p ON p.unit_id = a.unit_id AND p.account_id = a.id AND p.posted_on <= $2
			WHERE a.id = $1
			GROUP BY a.kind`, id, on).QueryRow(func(row pgx.Row) error {
			err := row.Scan(&kind, &total)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("scan balance: %w", err)
			}
			found = true
			return nil
		})
	})
	if err != nil {
		return 0, mapErr("balance", err)
	}
	if !found {
		return 0, ErrAccountNotFound
	}
	return ExactSum(0, change(Kind(kind), value.Rupiah(total)))
}

func nullDate(d value.Date) any {
	if d.IsZero() {
		return nil
	}
	return d
}

func scanMovement(id AccountID, kind Kind) pgx.RowToFunc[Movement] {
	return func(r pgx.CollectableRow) (Movement, error) {
		var (
			m               Movement
			source          string
			amount, running int64
			reversalOf      *value.ID
		)
		if err := r.Scan(&m.PostingID, &m.JournalID, &m.On, &m.RecordedAt, &amount, &source, &m.SourceRef,
			&reversalOf, &running); err != nil {
			return Movement{}, fmt.Errorf("scan movement: %w", err)
		}
		m.Account, m.Source = id, Source(source)
		if _, err := ExactSum(0, value.Rupiah(amount)); err != nil {
			return Movement{}, err
		}
		m.Change = change(kind, value.Rupiah(amount))
		if _, err := ExactSum(0, value.Rupiah(running)); err != nil {
			return Movement{}, err
		}
		m.BalanceAfter = change(kind, value.Rupiah(running))
		m.ReversalOf = deref(reversalOf)
		return m, nil
	}
}

// FeeReceivables reads the unit control total in the caller's report snapshot.
func (b *Book) FeeReceivables(ctx context.Context, tx pgx.Tx, on value.Date) (value.Rupiah, error) {
	var total value.Rupiah
	err := tx.QueryRow(ctx, `SELECT coalesce(sum(p.amount),0)::bigint FROM ledger_posting p JOIN ledger_account a ON a.id=p.account_id WHERE a.kind=$1 AND p.posted_on<=$2`, string(KindFeeReceivable), on).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("fee receivables: %w", err)
	}
	return total, nil
}
