package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// PolicyRecorder writes the audit entry and the events of a change in the transaction that stores it. action is
// "propose", "approve", "reject" or "withdraw".
type PolicyRecorder func(ctx context.Context, tx pgx.Tx, action string, c domain.Change) error

// Policies stores policy changes.
type Policies struct {
	pool   *pgxpool.Pool
	record PolicyRecorder
}

// NewPolicies returns the store. Without a recorder every write is refused, so no change goes unaudited.
func NewPolicies(pool *pgxpool.Pool, record PolicyRecorder) *Policies {
	return &Policies{pool: pool, record: record}
}

const changeColumns = `id, key, value, previous_value, effective_from, status, reason, proposed_by, created_at,
	decided_by, decided_at, decision_note, version`

func scanChange(row pgx.Row) (domain.Change, error) {
	var c domain.Change
	err := row.Scan(&c.ID, &c.Key, &c.Value, &c.Previous, &c.EffectiveFrom, &c.Status, &c.Reason, &c.ProposedBy,
		&c.CreatedAt, &c.DecidedBy, &c.DecidedAt, &c.Note, &c.Version)
	if err != nil {
		return c, fmt.Errorf("scan change: %w", err)
	}
	return c, nil
}

// A selected unit gives RLS exactly one readable unit, even for read-only members.
// An unselected foundation scope could mix several schools in one result.
func (p *Policies) read(ctx context.Context, fn func(*pgx.Batch)) error {
	if _, ok := tenancyUnit(ctx); !ok {
		return db.ErrNoUnit
	}
	return db.InTenantBatch(ctx, p.pool, fn)
}

const inForceSQL = `SELECT ` + changeColumns + ` FROM setting.policy_change
	WHERE key = $1 AND status = 'approved' AND effective_from <= $2
	ORDER BY effective_from DESC LIMIT 1`

// InForce returns the approved change in force on day on, or nil.
func (p *Policies) InForce(ctx context.Context, key string, on value.Date) (*domain.Change, error) {
	var out *domain.Change
	err := p.read(ctx, func(b *pgx.Batch) {
		b.Queue(inForceSQL, key, on).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				c, err := scanChange(rows)
				if err != nil {
					return err
				}
				out = &c
			}
			return rowsErr(rows)
		})
	})
	if err != nil {
		return nil, fmt.Errorf("value in force: %w", err)
	}
	return out, nil
}

func collect(rows pgx.Rows, add func(domain.Change)) error {
	for rows.Next() {
		c, err := scanChange(rows)
		if err != nil {
			return err
		}
		add(c)
	}
	return rowsErr(rows)
}

// Overview reads the current, upcoming and pending change of every key in one round trip.
func (p *Policies) Overview(ctx context.Context, today value.Date) (domain.Overview, error) {
	o := domain.Overview{Current: map[string]domain.Change{}, Upcoming: map[string]domain.Change{}, Pending: map[string]domain.Change{}}
	const from = ` ` + changeColumns + ` FROM setting.policy_change WHERE `
	err := p.read(ctx, func(b *pgx.Batch) {
		queue := func(m map[string]domain.Change, sql string, args ...any) {
			b.Queue(sql, args...).Query(func(rows pgx.Rows) error {
				return collect(rows, func(c domain.Change) { m[c.Key] = c })
			})
		}
		queue(o.Current, `SELECT DISTINCT ON (key)`+from+`status = 'approved' AND effective_from <= $1 ORDER BY key, effective_from DESC`, today)
		queue(o.Upcoming, `SELECT DISTINCT ON (key)`+from+`status = 'approved' AND effective_from > $1 ORDER BY key, effective_from`, today)
		queue(o.Pending, `SELECT`+from+`status = 'proposed'`)
	})
	if err != nil {
		return domain.Overview{}, fmt.Errorf("policy overview: %w", err)
	}
	return o, nil
}

// Changes lists changes, newest first.
func (p *Policies) Changes(ctx context.Context, f application.ChangeFilter) ([]domain.Change, error) {
	var afterAt, afterID any
	if f.After != nil {
		afterAt, afterID = f.After.CreatedAt, f.After.ID
	}
	var out []domain.Change
	err := p.read(ctx, func(b *pgx.Batch) {
		b.Queue(`SELECT `+changeColumns+` FROM setting.policy_change
			WHERE ($1 = '' OR key = $1) AND ($2 = '' OR status = $2)
			  AND ($3::timestamptz IS NULL OR created_at < $3 OR created_at = $3 AND id > $4)
			ORDER BY created_at DESC, id LIMIT $5`, f.Key, f.Status, afterAt, afterID, f.Limit).Query(func(rows pgx.Rows) error {
			return collect(rows, func(c domain.Change) { out = append(out, c) })
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list policy changes: %w", err)
	}
	return out, nil
}

// Change returns one change of the unit.
func (p *Policies) Change(ctx context.Context, id value.ID) (domain.Change, error) {
	var out *domain.Change
	err := p.read(ctx, func(b *pgx.Batch) {
		b.Queue(`SELECT `+changeColumns+` FROM setting.policy_change WHERE id = $1`,
			id).Query(func(rows pgx.Rows) error {
			return collect(rows, func(c domain.Change) { out = &c })
		})
	})
	if err != nil {
		return domain.Change{}, fmt.Errorf("get policy change: %w", err)
	}
	if out == nil {
		return domain.Change{}, domain.ErrChangeNotFound
	}
	return *out, nil
}

func (p *Policies) write(ctx context.Context, fn func(tx pgx.Tx) error) error {
	if _, ok := tenancyUnit(ctx); !ok {
		return db.ErrNoUnit
	}
	if p.record == nil {
		return domain.ErrAuditUnavailable
	}
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return fmt.Errorf("scope: %w", err)
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("policy write: %w", err)
	}
	return nil
}

// lockKey queues every write of one key in the unit, so superseding and the one-proposal rule see each other.
func lockKey(ctx context.Context, tx pgx.Tx, name string) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text || $1, 0))`, name); err != nil {
		return fmt.Errorf("lock %s: %w", name, err)
	}
	return nil
}

const supersedeSQL = `UPDATE setting.policy_change SET status = 'superseded', version = version + 1
	WHERE unit_id = (SELECT tenancy.current_unit()) AND key = $1 AND effective_from = $2 AND status = 'approved'`

// A key answers with its first result for seven days.
const (
	submissionSQL = `SELECT request_hash, response FROM setting.idempotency
	WHERE unit_id = (SELECT tenancy.current_unit()) AND key = $1 AND created_at > now()-interval '7 days'`
	storeSubmissionSQL = `INSERT INTO setting.idempotency (key, request_hash, response) VALUES ($1,$2,$3)
	ON CONFLICT (unit_id,key) DO UPDATE SET request_hash=excluded.request_hash,
	response=excluded.response,created_at=excluded.created_at`
)

// replay fills out with the change first stored for this submission, if there is one.
func replay(ctx context.Context, tx pgx.Tx, s application.Submission, out *domain.Change) (bool, error) {
	var hash, raw []byte
	err := tx.QueryRow(ctx, submissionSQL, s.Key).Scan(&hash, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("load submission: %w", err)
	}
	if !bytes.Equal(hash, s.Digest[:]) {
		return false, domain.ErrKeyReused
	}
	var stored domain.Change
	if err := json.Unmarshal(raw, &stored); err != nil {
		return false, fmt.Errorf("decode response: %w", err)
	}
	if stored.ProposedBy != out.ProposedBy {
		return false, domain.ErrKeyReused
	}
	stored.Replayed = true
	*out = stored
	return true, nil
}

// Create stores a change, or returns the one first stored for the same submission.
func (p *Policies) Create(ctx context.Context, c domain.Change, s application.Submission, today value.Date) (domain.Change, error) {
	out := c
	err := p.write(ctx, func(tx pgx.Tx) error {
		if err := lockKey(ctx, tx, "idempotency:"+s.Key); err != nil {
			return err
		}
		replayed, err := replay(ctx, tx, s, &out)
		if err != nil || replayed {
			return err
		}
		if out.EffectiveFrom.Before(today) {
			return domain.ErrDatePassed
		}
		if err := lockKey(ctx, tx, out.Key); err != nil {
			return err
		}
		switch before, err := scanChange(tx.QueryRow(ctx, inForceSQL, out.Key, out.EffectiveFrom)); {
		case err == nil:
			out.Previous = &before.Value
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("previous value: %w", err)
		}
		if out.Status == domain.Approved {
			if _, err := tx.Exec(ctx, supersedeSQL, out.Key, out.EffectiveFrom); err != nil {
				return fmt.Errorf("supersede: %w", err)
			}
		}
		if err := insert(ctx, tx, out); err != nil {
			return err
		}
		raw, err := json.Marshal(out)
		if err != nil {
			return fmt.Errorf("encode response: %w", err)
		}
		if _, err := tx.Exec(ctx, storeSubmissionSQL, s.Key, s.Digest[:], raw); err != nil {
			return fmt.Errorf("store submission: %w", err)
		}
		return p.record(ctx, tx, "propose", out)
	})
	if err != nil {
		return domain.Change{}, fmt.Errorf("create policy change: %w", err)
	}
	return out, nil
}

// insert adds the change, refusing a second proposal for the same key.
func insert(ctx context.Context, tx pgx.Tx, c domain.Change) error {
	_, err := tx.Exec(ctx, `INSERT INTO setting.policy_change
		(id, key, value, previous_value, effective_from, status, reason, proposed_by, created_at, decided_by, decided_at, version)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		c.ID, c.Key, c.Value, c.Previous, c.EffectiveFrom, c.Status, c.Reason, c.ProposedBy, c.CreatedAt,
		c.DecidedBy, c.DecidedAt, c.Version)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "policy_one_proposed" {
		return domain.ErrChangePending
	}
	if err != nil {
		return fmt.Errorf("insert change: %w", err)
	}
	return nil
}

// Decide locks the change, applies decide and stores what it returns.
func (p *Policies) Decide(ctx context.Context, id value.ID, d domain.Decision, decide func(domain.Change) (domain.Change, error)) (domain.Change, error) {
	var out domain.Change
	err := p.write(ctx, func(tx pgx.Tx) error {
		cur, err := scanChange(tx.QueryRow(ctx, `SELECT `+changeColumns+` FROM setting.policy_change
			WHERE unit_id = (SELECT tenancy.current_unit()) AND id = $1 FOR UPDATE`, id))
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrChangeNotFound
		}
		if err != nil {
			return fmt.Errorf("lock change: %w", err)
		}
		if out, err = decide(cur); err != nil {
			return err
		}
		if out.Status == domain.Approved {
			if err := lockKey(ctx, tx, out.Key); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, supersedeSQL, out.Key, out.EffectiveFrom); err != nil {
				return fmt.Errorf("supersede: %w", err)
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE setting.policy_change SET status=$2, decided_by=$3, decided_at=$4, decision_note=$5, version=$6
			WHERE id=$1`, out.ID, out.Status, out.DecidedBy, out.DecidedAt, out.Note, out.Version); err != nil {
			return fmt.Errorf("store decision: %w", err)
		}
		return p.record(ctx, tx, string(d), out)
	})
	if err != nil {
		return domain.Change{}, fmt.Errorf("decide policy change: %w", err)
	}
	return out, nil
}

// InForceAll returns the approved changes in force on day on, by key.
func (p *Policies) InForceAll(ctx context.Context, keys []string, on value.Date) (map[string]domain.Change, error) {
	out := make(map[string]domain.Change, len(keys))
	err := p.read(ctx, func(b *pgx.Batch) {
		b.Queue(`SELECT DISTINCT ON (key) `+changeColumns+` FROM setting.policy_change
 WHERE key = ANY($1) AND status = 'approved' AND effective_from <= $2 ORDER BY key, effective_from DESC`, keys, on).Query(func(rows pgx.Rows) error {
			return collect(rows, func(c domain.Change) { out[c.Key] = c })
		})
	})
	if err != nil {
		return nil, fmt.Errorf("values in force: %w", err)
	}
	return out, nil
}

// InForceBetween returns, oldest first, the approved change of each key in force on first and every later one up to last.
func (p *Policies) InForceBetween(ctx context.Context, keys []string, first, last value.Date) ([]domain.Change, error) {
	var out []domain.Change
	err := p.read(ctx, func(b *pgx.Batch) {
		b.Queue(`SELECT `+changeColumns+` FROM setting.policy_change c
 WHERE key = ANY($1) AND status = 'approved' AND effective_from <= $3 AND effective_from >= coalesce(
   (SELECT max(effective_from) FROM setting.policy_change WHERE key = c.key AND status = 'approved' AND effective_from <= $2), '-infinity')
 ORDER BY effective_from`, keys, first, last).Query(func(rows pgx.Rows) error {
			return collect(rows, func(c domain.Change) { out = append(out, c) })
		})
	})
	if err != nil {
		return nil, fmt.Errorf("values over a period: %w", err)
	}
	return out, nil
}

func rowsErr(rows pgx.Rows) error {
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read changes: %w", err)
	}
	return nil
}
