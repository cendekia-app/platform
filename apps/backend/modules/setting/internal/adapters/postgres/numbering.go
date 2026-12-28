// Package postgres implements setting's ports on PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// seriesNamespace makes a series' ID the same virtual ID before and after its row exists.
var seriesNamespace = uuid.MustParse("6f1d3a52-0c7e-5b3a-9e41-2b8c1f0d7a64")

// FieldChange is one changed field of a series, with its old and new value.
type FieldChange struct {
	Field    string
	Old, New any
}

// SeriesAudit is an operator's change to a series, for the audit trail.
type SeriesAudit struct {
	SeriesID value.ID
	Code     string
	Changes  []FieldChange
}

// Auditor records a series change in tx, the transaction that makes it; an error undoes the change.
type Auditor func(ctx context.Context, tx pgx.Tx, a SeriesAudit) error

// Numbering stores number series, their counters and the numbers they issued.
type Numbering struct {
	pool  *pgxpool.Pool
	clock value.Clock
	defs  map[string]domain.SeriesDef
	audit Auditor
}

// WithAudit makes every change to a series write to the audit trail in its own transaction. Without it, changes fail.
func (n *Numbering) WithAudit(a Auditor) *Numbering {
	n.audit = a
	return n
}

// NewNumbering returns the store for the registered series.
func NewNumbering(pool *pgxpool.Pool, clock value.Clock, defs []domain.SeriesDef) *Numbering {
	m := make(map[string]domain.SeriesDef, len(defs))
	for _, d := range defs {
		m[d.Code] = d
	}
	return &Numbering{pool: pool, clock: clock, defs: m}
}

func seriesID(unit value.ID, code string) value.ID {
	return uuid.NewSHA1(seriesNamespace, []byte(unit.String()+"/"+code))
}

func (n *Numbering) unit(ctx context.Context) (value.ID, error) {
	s, ok := tenancyUnit(ctx)
	if !ok {
		return value.ID{}, db.ErrNoUnit
	}
	return s, nil
}

const ensureSeriesSQL = `INSERT INTO setting.number_series (id, code, format, reset_period, start_at)
VALUES ($1, $2, $3, $4, 1) ON CONFLICT DO NOTHING`

// share locks the series row against a concurrent change while this transaction issues a number.
const shareSeriesSQL = `SELECT id, format, reset_period, start_at FROM setting.number_series
WHERE unit_id = (SELECT tenancy.current_unit()) AND code = $1 FOR SHARE`

const nextSeqSQL = `INSERT INTO setting.number_counter (series_id, period, last_seq)
VALUES ($1, $2, $3::bigint + $4::bigint - 1)
ON CONFLICT (series_id, period) DO UPDATE SET last_seq = setting.number_counter.last_seq + $4
RETURNING last_seq`

const insertIssuedSQL = `INSERT INTO setting.issued_number (id, series_id, period, seq, number, issued_on)
SELECT id, $2, $3, $4::bigint + position, number, $6
FROM unnest($1::uuid[], $5::text[]) WITH ORDINALITY AS issued(id, number, position)`

// NextNumber issues the series' next number inside tx, the caller's transaction with the unit scope already set
// (FR-016..FR-018). The counter row stays locked until the caller commits or rolls back, so concurrent callers queue,
// a rollback undoes the increment, and committed numbers have no gap.
//
// The lock lasts to the end of the caller's transaction. A caller that issues from two series in one transaction takes
// them in a fixed order, series code ascending, so two such callers never wait on each other.
func (n *Numbering) NextNumber(ctx context.Context, tx pgx.Tx, code string, on value.Date) (string, error) {
	numbers, err := n.NextNumbers(ctx, tx, code, on, 1)
	if err != nil {
		return "", err
	}
	return numbers[0], nil
}

// NextNumbers locks the same series and period once for the whole batch, in the order used by NextNumber.
func (n *Numbering) NextNumbers(ctx context.Context, tx pgx.Tx, code string, on value.Date, count int) ([]string, error) {
	if count < 0 || count > 60 {
		return nil, fmt.Errorf("invalid number count %d for %q", count, code)
	}
	if count == 0 {
		return nil, nil
	}
	def, ok := n.defs[code]
	if !ok {
		return nil, fmt.Errorf("next number of %q: %w", code, domain.ErrUnknownSeries)
	}
	unit, err := n.unit(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, ensureSeriesSQL, seriesID(unit, code), code, def.DefaultFormat, string(def.DefaultReset)); err != nil {
		return nil, fmt.Errorf("ensure series %q: %w", code, err)
	}
	var (
		id            value.ID
		format, reset string
		startAt, last int64
	)
	if err = tx.QueryRow(ctx, shareSeriesSQL, code).Scan(&id, &format, &reset, &startAt); err != nil {
		return nil, fmt.Errorf("read series %q: %w", code, err)
	}
	period := domain.PeriodKey(domain.Reset(reset), on)
	if err = tx.QueryRow(ctx, nextSeqSQL, id, period, startAt, count).Scan(&last); err != nil {
		return nil, fmt.Errorf("next sequence of %q: %w", code, err)
	}
	before := last - int64(count)
	ids := make([]value.ID, count)
	numbers := make([]string, count)
	for i := range numbers {
		ids[i] = value.NewID()
		numbers[i] = domain.Expand(format, before+int64(i+1), on)
	}
	if _, err = tx.Exec(ctx, insertIssuedSQL, ids, id, period, before, numbers, on); err != nil {
		return nil, fmt.Errorf("record numbers of %q: %w", code, err)
	}
	return numbers, nil
}

type seriesRow struct {
	id                 value.ID
	code, format, rset string
	startAt            int64
	version            int32
}

func (n *Numbering) view(r seriesRow, title string, today value.Date, last *int64) domain.Series {
	next := r.startAt
	if last != nil {
		next = *last + 1
	}
	return domain.Series{
		ID: r.id, Code: r.code, Title: title, Format: r.format, Reset: domain.Reset(r.rset),
		StartAt: r.startAt, Version: r.version, NextNumber: domain.Expand(r.format, next, today),
	}
}

// loadSeries reads the unit's series rows and their counters for the periods that can be current today.
func (n *Numbering) loadSeries(ctx context.Context, today value.Date) (map[string]seriesRow, map[value.ID]map[string]int64, error) {
	rows := map[string]seriesRow{}
	counters := map[value.ID]map[string]int64{}
	periods := []string{domain.PeriodKey(domain.Yearly, today), domain.PeriodKey(domain.Monthly, today), "all"}
	err := db.InTenantBatch(ctx, n.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT id, code, format, reset_period, start_at, version FROM setting.number_series
			WHERE unit_id = (SELECT tenancy.current_unit())`).Query(func(r pgx.Rows) error {
			for r.Next() {
				var s seriesRow
				if err := r.Scan(&s.id, &s.code, &s.format, &s.rset, &s.startAt, &s.version); err != nil {
					return fmt.Errorf("scan series: %w", err)
				}
				rows[s.code] = s
			}
			return r.Err()
		})
		b.Queue(`SELECT series_id, period, last_seq FROM setting.number_counter
			WHERE unit_id = (SELECT tenancy.current_unit()) AND period = ANY($1)`, periods).Query(func(r pgx.Rows) error {
			for r.Next() {
				var id value.ID
				var period string
				var seq int64
				if err := r.Scan(&id, &period, &seq); err != nil {
					return fmt.Errorf("scan counter: %w", err)
				}
				if counters[id] == nil {
					counters[id] = map[string]int64{}
				}
				counters[id][period] = seq
			}
			return r.Err()
		})
	})
	if err != nil {
		return nil, nil, fmt.Errorf("load number series: %w", err)
	}
	return rows, counters, nil
}

// codesAfter returns the stored and registered series codes after the given code, sorted.
func (n *Numbering) codesAfter(rows map[string]seriesRow, after string) []string {
	seen := map[string]struct{}{}
	for c := range rows {
		seen[c] = struct{}{}
	}
	for c := range n.defs {
		seen[c] = struct{}{}
	}
	codes := make([]string, 0, len(seen))
	for c := range seen {
		if c > after {
			codes = append(codes, c)
		}
	}
	sort.Strings(codes)
	return codes
}

// ListSeries returns the unit's series ordered by code, each with the number the next caller would get today.
func (n *Numbering) ListSeries(ctx context.Context, after string, limit int, today value.Date) ([]domain.Series, error) {
	unit, err := n.unit(ctx)
	if err != nil {
		return nil, err
	}
	rows, counters, err := n.loadSeries(ctx, today)
	if err != nil {
		return nil, err
	}
	var out []domain.Series
	for _, c := range n.codesAfter(rows, after) {
		if len(out) == limit {
			break
		}
		row, ok := rows[c]
		def := n.defs[c]
		if !ok { // registered, not used by this unit yet: show its defaults under the ID it will get
			row = seriesRow{id: seriesID(unit, c), code: c, format: def.DefaultFormat, rset: string(def.DefaultReset), startAt: 1, version: 1}
		}
		var last *int64
		if v, found := counters[row.id][domain.PeriodKey(domain.Reset(row.rset), today)]; found {
			last = &v
		}
		out = append(out, n.view(row, titleOf(def, c), today, last))
	}
	return out, nil
}

func titleOf(def domain.SeriesDef, code string) string {
	if def.Title != "" {
		return def.Title
	}
	return code
}

// ensureRegistered creates the row of a registered series the unit never used, under its stable ID.
func (n *Numbering) ensureRegistered(ctx context.Context, tx pgx.Tx, unit, id value.ID) error {
	for code, def := range n.defs {
		if seriesID(unit, code) != id {
			continue
		}
		if _, err := tx.Exec(ctx, ensureSeriesSQL, id, code, def.DefaultFormat, string(def.DefaultReset)); err != nil {
			return fmt.Errorf("ensure series %q: %w", code, err)
		}
	}
	return nil
}

// lockSeries reads the series row under FOR UPDATE and checks the caller's version.
func lockSeries(ctx context.Context, tx pgx.Tx, id value.ID, version int32) (seriesRow, error) {
	var cur seriesRow
	err := tx.QueryRow(ctx, `SELECT id, code, format, reset_period, start_at, version FROM setting.number_series
		WHERE id = $1 AND unit_id = (SELECT tenancy.current_unit()) FOR UPDATE`, id).Scan(&cur.id, &cur.code, &cur.format, &cur.rset, &cur.startAt, &cur.version)
	if errors.Is(err, pgx.ErrNoRows) {
		return cur, domain.ErrSeriesNotFound
	}
	if err != nil {
		return cur, fmt.Errorf("lock series: %w", err)
	}
	if cur.version != version {
		return cur, domain.ErrStaleVersion
	}
	return cur, nil
}

// applyChange returns the row as changed and checked against the grammar.
func applyChange(cur seriesRow, ch domain.SeriesChange) (seriesRow, error) {
	next := cur
	if ch.Format != nil {
		next.format = *ch.Format
	}
	if ch.Reset != nil {
		next.rset = string(*ch.Reset)
	}
	if ch.StartAt != nil {
		if *ch.StartAt < 1 || *ch.StartAt > domain.MaxSeq {
			return cur, domain.Invalid("awal urutan harus antara 1 dan 999999999")
		}
		next.startAt = *ch.StartAt
	}
	if err := domain.ValidateFormat(next.format, domain.Reset(next.rset)); err != nil {
		return cur, err
	}
	next.version = cur.version + 1
	return next, nil
}

// currentLast returns the last sequence issued in the row's period today, or nil when none.
func currentLast(ctx context.Context, tx pgx.Tx, r seriesRow, today value.Date) (*int64, error) {
	var seq int64
	err := tx.QueryRow(ctx, `SELECT last_seq FROM setting.number_counter WHERE series_id=$1 AND period=$2`, r.id,
		domain.PeriodKey(domain.Reset(r.rset), today)).Scan(&seq)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read counter: %w", err)
	}
	return &seq, nil
}

// record writes the fields that changed to the audit trail in the transaction that changed them.
func (n *Numbering) record(ctx context.Context, tx pgx.Tx, cur, next seriesRow) error {
	var changes []FieldChange
	if cur.format != next.format {
		changes = append(changes, FieldChange{Field: "format", Old: cur.format, New: next.format})
	}
	if cur.rset != next.rset {
		changes = append(changes, FieldChange{Field: "resetPeriod", Old: cur.rset, New: next.rset})
	}
	if cur.startAt != next.startAt {
		changes = append(changes, FieldChange{Field: "startAt", Old: cur.startAt, New: next.startAt})
	}
	if len(changes) == 0 {
		return nil
	}
	if err := n.audit(ctx, tx, SeriesAudit{SeriesID: cur.id, Code: cur.code, Changes: changes}); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrAuditUnavailable, err)
	}
	return nil
}

// UpdateSeries changes a series in one transaction under a row lock: a concurrent issuer finishes first, and a
// number issued meanwhile makes the series "in use" (FR-020).
func (n *Numbering) UpdateSeries(ctx context.Context, id value.ID, version int32, ch domain.SeriesChange, today value.Date) (domain.Series, error) {
	unit, err := n.unit(ctx)
	if err != nil {
		return domain.Series{}, err
	}
	if n.audit == nil {
		return domain.Series{}, fmt.Errorf("update number series: %w", domain.ErrAuditUnavailable)
	}
	var out domain.Series
	err = pgx.BeginFunc(ctx, n.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return fmt.Errorf("scope: %w", err)
		}
		if err := n.ensureRegistered(ctx, tx, unit, id); err != nil {
			return err
		}
		cur, err := lockSeries(ctx, tx, id, version)
		if err != nil {
			return err
		}
		next, err := applyChange(cur, ch)
		if err != nil {
			return err
		}
		if err := checkNotInUse(ctx, tx, cur, next, today); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE setting.number_series SET format=$2, reset_period=$3, start_at=$4, version=$5 WHERE id=$1`,
			id, next.format, next.rset, next.startAt, next.version); err != nil {
			return fmt.Errorf("update series: %w", err)
		}
		if err := n.record(ctx, tx, cur, next); err != nil {
			return err
		}
		last, err := currentLast(ctx, tx, next, today)
		if err != nil {
			return err
		}
		out = n.view(next, titleOf(n.defs[next.code], next.code), today, last)
		return nil
	})
	if err != nil {
		return domain.Series{}, fmt.Errorf("update number series: %w", err)
	}
	return out, nil
}

// checkNotInUse refuses a new reset period after any number was issued, and a new start for a period that issued one.
func checkNotInUse(ctx context.Context, tx pgx.Tx, cur, next seriesRow, today value.Date) error {
	if next.rset != cur.rset {
		var any bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM setting.issued_number WHERE series_id=$1)`, cur.id).Scan(&any); err != nil {
			return fmt.Errorf("check issued numbers: %w", err)
		}
		if any {
			return domain.ErrSeriesInUse
		}
	}
	if next.startAt != cur.startAt {
		var used bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM setting.number_counter WHERE series_id=$1 AND period=$2)`, cur.id,
			domain.PeriodKey(domain.Reset(next.rset), today)).Scan(&used); err != nil {
			return fmt.Errorf("check counter: %w", err)
		}
		if used {
			return domain.ErrSeriesInUse
		}
	}
	return nil
}

// ListIssued returns the numbers a series issued in a period, in sequence order after afterSeq.
func (n *Numbering) ListIssued(ctx context.Context, id value.ID, period string, afterSeq int64, limit int) ([]domain.Issued, error) {
	var out []domain.Issued
	found := false
	err := db.InTenantBatch(ctx, n.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT EXISTS (SELECT 1 FROM setting.number_series WHERE id = $1 AND unit_id = (SELECT tenancy.current_unit()))`, id).QueryRow(func(r pgx.Row) error {
			if err := r.Scan(&found); err != nil {
				return fmt.Errorf("scan series exists: %w", err)
			}
			return nil
		})
		b.Queue(`SELECT seq, number, period, issued_on, issued_at FROM setting.issued_number
			WHERE series_id = $1 AND unit_id = (SELECT tenancy.current_unit()) AND period = $2 AND seq > $3
			ORDER BY seq LIMIT $4`, id, period, afterSeq, limit).Query(func(r pgx.Rows) error {
			for r.Next() {
				var i domain.Issued
				if err := r.Scan(&i.Seq, &i.Number, &i.Period, &i.IssuedOn, &i.IssuedAt); err != nil {
					return fmt.Errorf("scan issued number: %w", err)
				}
				out = append(out, i)
			}
			return r.Err()
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list issued numbers: %w", err)
	}
	if !found {
		// A registered series the unit has not used yet has no numbers; any other ID is not this unit's.
		unit, uerr := n.unit(ctx)
		if uerr == nil {
			for code := range n.defs {
				if seriesID(unit, code) == id {
					return []domain.Issued{}, nil
				}
			}
		}
		return nil, domain.ErrSeriesNotFound
	}
	return out, nil
}
