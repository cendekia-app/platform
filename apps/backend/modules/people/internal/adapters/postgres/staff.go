package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// StaffStore is the PostgreSQL application.StaffStore. Staff belong to the foundation; every read here goes through
// row-level security, so a unit sees only staff with an assignment it may read. Nothing here logs or wraps a name,
// NIK, NIP, NUPTK, email or phone.
type StaffStore struct{ *StudentStore }

var _ application.StaffStore = (*StaffStore)(nil)

// NewStaffStore shares the student store's pool, audit and foundation ports.
func NewStaffStore(s *StudentStore) *StaffStore { return &StaffStore{s} }

const staffColumns = `s.id, s.full_name, s.name_key, s.gender, coalesce(s.nip,''), coalesce(s.nuptk,''),
 coalesce(s.email,''), coalesce(s.phone,''), coalesce(s.nik_last_four,''), s.version`

func scanStaff(row pgx.Row) (domain.Staff, error) {
	var s domain.Staff
	var gender string
	err := row.Scan(&s.ID, &s.FullName, &s.NameKey, &gender, &s.NIP, &s.NUPTK, &s.Email, &s.Phone, &s.NIKLastFour, &s.Version)
	s.Gender = domain.Gender(gender)
	if err != nil {
		return s, fmt.Errorf("scan staff: %w", err)
	}
	return s, nil
}

// assignments loads the unit's assignments of the given staff, oldest first.
func assignments(ctx context.Context, tx pgx.Tx, unit value.ID, staff []domain.Staff) error {
	ids := make([]value.ID, len(staff))
	index := make(map[value.ID]int, len(staff))
	for i, s := range staff {
		ids[i], index[s.ID] = s.ID, i
	}
	rows, err := tx.Query(ctx, `SELECT id, staff_id, position, starts_on, ends_on, version FROM staff_assignment
 WHERE unit_id = $1 AND staff_id = ANY($2) ORDER BY starts_on, id`, unit, ids)
	if err != nil {
		return fmt.Errorf("list assignments: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var a domain.StaffAssignment
		var owner value.ID
		var starts, ends pgtype.Date
		if err := rows.Scan(&a.ID, &owner, &a.Position, &starts, &ends, &a.Version); err != nil {
			return fmt.Errorf("scan assignment: %w", err)
		}
		a.StartsOn = db.ReadDate(starts)
		if ends.Valid {
			a.EndsOn = db.ReadDate(ends)
		}
		staff[index[owner]].Assignments = append(staff[index[owner]].Assignments, a)
	}
	return rows.Err() //nolint:wrapcheck // pgx's own iteration error
}

func getStaff(ctx context.Context, tx pgx.Tx, unit, id value.ID, lock bool) (domain.Staff, error) {
	suffix := ""
	if lock {
		suffix = " FOR UPDATE OF s"
	}
	s, err := scanStaff(tx.QueryRow(ctx, `SELECT `+staffColumns+` FROM staff s WHERE s.id = $1
 AND EXISTS (SELECT 1 FROM staff_assignment a WHERE a.staff_id = s.id AND a.unit_id = $2)`+suffix, id, unit))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Staff{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Staff{}, err
	}
	list := []domain.Staff{s}
	if err := assignments(ctx, tx, unit, list); err != nil {
		return domain.Staff{}, err
	}
	return list[0], nil
}

// Get implements application.StaffStore.
func (s *StaffStore) Get(ctx context.Context, id value.ID) (domain.Staff, error) {
	var out domain.Staff
	err := s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		var err error
		out, err = getStaff(ctx, tx, unit, id, false)
		return err
	})
	return out, err
}

// List implements application.StaffStore (FR-056): name by substring of the normalized name, NIP and NUPTK by prefix,
// among staff with an assignment in the unit.
func (s *StaffStore) List(ctx context.Context, q application.StaffQuery) ([]domain.Staff, string, error) {
	cur, err := readCursor(q.After)
	if err != nil {
		return nil, "", err
	}
	var (
		page []domain.Staff
		next string
	)
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		rows, err := tx.Query(ctx, `SELECT `+staffColumns+` FROM staff s
 WHERE EXISTS (SELECT 1 FROM staff_assignment a WHERE a.staff_id = s.id AND a.unit_id = $1
   AND ($2 OR a.ends_on IS NULL OR a.ends_on >= $3) AND ($4 = '' OR a.position = $4))
 AND ($5 = '' OR strpos(s.name_key, $6) > 0 OR starts_with(coalesce(s.nip,''), $5) OR starts_with(coalesce(s.nuptk,''), $5))
 AND (NOT $7 OR (s.name_key, s.id) > ($8, $9))
 ORDER BY s.name_key, s.id LIMIT $10`,
			unit, q.IncludeEnded, db.RequiredDate(q.On), q.Position, q.Q, domain.NameKey(q.Q), q.After != "", cur.Key, cur.ID, q.Limit+1)
		if err != nil {
			return fmt.Errorf("list staff: %w", err)
		}
		for rows.Next() {
			st, err := scanStaff(rows)
			if err != nil {
				rows.Close()
				return fmt.Errorf("scan staff: %w", err)
			}
			page = append(page, st)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("list staff: %w", err)
		}
		if int32(len(page)) > q.Limit { //nolint:gosec // at most limit+1 rows
			page = page[:q.Limit]
			last := page[len(page)-1]
			next = writeCursor(cursor{Key: last.NameKey, ID: last.ID})
		}
		if len(page) == 0 {
			return nil
		}
		return assignments(ctx, tx, unit, page)
	})
	if err != nil {
		return nil, "", err
	}
	return page, next, nil
}

// Write implements application.StaffStore.
func (s *StaffStore) Write(ctx context.Context, fn func(application.StaffWriter) error) error {
	return s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		return fn(&staffWriter{store: s, tx: tx, unit: unit})
	})
}

type staffWriter struct {
	store *StaffStore
	tx    pgx.Tx
	unit  value.ID
}

func (w *staffWriter) Get(ctx context.Context, id value.ID) (domain.Staff, error) {
	return getStaff(ctx, w.tx, w.unit, id, true)
}

func (w *staffWriter) OwnerOf(ctx context.Context, assignment value.ID) (value.ID, error) {
	var staff value.ID
	err := w.tx.QueryRow(ctx, `SELECT staff_id FROM staff_assignment WHERE id = $1 AND unit_id = $2`, assignment, w.unit).Scan(&staff)
	if errors.Is(err, pgx.ErrNoRows) {
		return value.ID{}, domain.ErrNotFound
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("find assignment: %w", err)
	}
	return staff, nil
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (w *staffWriter) Insert(ctx context.Context, s domain.Staff, nik *application.SealedNIK) error {
	var ciphertext, digest any
	var version, last any
	if nik != nil {
		ciphertext, digest, version, last = nik.Ciphertext, nik.Digest, nik.KeyVersion, nik.LastFour
	}
	if _, err := w.tx.Exec(ctx, `INSERT INTO staff (id, full_name, name_key, gender, nik_ciphertext, nik_key_version, nik_digest,
 nik_last_four, nip, nuptk, email, phone) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		s.ID, s.FullName, s.NameKey, string(s.Gender), ciphertext, version, digest, last,
		nilIfEmpty(s.NIP), nilIfEmpty(s.NUPTK), nilIfEmpty(s.Email), nilIfEmpty(s.Phone)); err != nil {
		return mapStaffError(err)
	}
	return w.AddAssignment(ctx, s.ID, s.Assignments[0])
}

func (w *staffWriter) Update(ctx context.Context, s domain.Staff, previous int32, nik application.NIKChange) error {
	args := []any{s.ID, previous, s.Version, s.FullName, s.NameKey, string(s.Gender), nilIfEmpty(s.NIP), nilIfEmpty(s.NUPTK),
		nilIfEmpty(s.Email), nilIfEmpty(s.Phone), nik.Changed, nil, nil, nil, nil}
	if nik.New != nil {
		args[11], args[12], args[13], args[14] = nik.New.Ciphertext, nik.New.KeyVersion, nik.New.Digest, nik.New.LastFour
	}
	tag, err := w.tx.Exec(ctx, `UPDATE staff SET version = $3, full_name = $4, name_key = $5, gender = $6, nip = $7, nuptk = $8,
 email = $9, phone = $10, updated_at = now(),
 nik_ciphertext = CASE WHEN $11 THEN $12 ELSE nik_ciphertext END, nik_key_version = CASE WHEN $11 THEN $13 ELSE nik_key_version END,
 nik_digest = CASE WHEN $11 THEN $14 ELSE nik_digest END, nik_last_four = CASE WHEN $11 THEN $15 ELSE nik_last_four END
 WHERE id = $1 AND version = $2`, args...)
	if err != nil {
		return mapStaffError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrVersionMismatch
	}
	return nil
}

func (w *staffWriter) AddAssignment(ctx context.Context, staff value.ID, a domain.StaffAssignment) error {
	if _, err := w.tx.Exec(ctx, `INSERT INTO staff_assignment (id, staff_id, position, starts_on, version) VALUES ($1,$2,$3,$4,$5)`,
		a.ID, staff, a.Position, db.RequiredDate(a.StartsOn), a.Version); err != nil {
		return mapStaffError(err)
	}
	return nil
}

func (w *staffWriter) SaveAssignment(ctx context.Context, a domain.StaffAssignment, previous int32) error {
	var ends pgtype.Date
	if !a.EndsOn.IsZero() {
		ends = db.RequiredDate(a.EndsOn)
	}
	tag, err := w.tx.Exec(ctx, `UPDATE staff_assignment SET position = $3, ends_on = $4, version = $5, updated_at = now()
 WHERE id = $1 AND version = $2 AND unit_id = $6`, a.ID, previous, a.Position, ends, a.Version, w.unit)
	if err != nil {
		return mapStaffError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrVersionMismatch
	}
	return nil
}

func (w *staffWriter) Match(ctx context.Context, nikDigest []byte, nip, nuptk, email string) ([]application.StaffMatchRow, error) {
	var digest any
	if nikDigest != nil {
		digest = nikDigest
	}
	rows, err := w.tx.Query(ctx, `SELECT id, full_name, assigned FROM people.match_staff($1, $2, $3, $4)`,
		digest, nilIfEmpty(nip), nilIfEmpty(nuptk), nilIfEmpty(email))
	if err != nil {
		return nil, fmt.Errorf("match staff: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (application.StaffMatchRow, error) {
		var m application.StaffMatchRow
		return m, r.Scan(&m.ID, &m.FullName, &m.Assigned)
	})
	if err != nil {
		return nil, fmt.Errorf("match staff: %w", err)
	}
	return out, nil
}

func (w *staffWriter) IssueMatch(ctx context.Context, subject string, staff value.ID, digest []byte, expires time.Time) error {
	if _, err := w.tx.Exec(ctx, `INSERT INTO staff_match (id, subject, staff_id, token_digest, expires_at) VALUES ($1,$2,$3,$4,$5)`,
		value.NewID(), subject, staff, digest, expires); err != nil {
		return fmt.Errorf("issue match token: %w", err)
	}
	return nil
}

func (w *staffWriter) RedeemMatch(ctx context.Context, subject string, digest []byte, now time.Time) (value.ID, error) {
	var staff value.ID
	err := w.tx.QueryRow(ctx, `SELECT staff_id FROM staff_match WHERE token_digest = $1 AND subject = $2 AND expires_at > $3`,
		digest, subject, now).Scan(&staff)
	if errors.Is(err, pgx.ErrNoRows) {
		return value.ID{}, domain.ErrMatchTokenInvalid
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("redeem match token: %w", err)
	}
	return staff, nil
}

func (w *staffWriter) MatchesSince(ctx context.Context, subject string, since time.Time) (int, error) {
	var n int
	if err := w.tx.QueryRow(ctx, `SELECT count(*) FROM staff_match WHERE subject = $1 AND created_at > $2`, subject, since).Scan(&n); err != nil {
		return 0, fmt.Errorf("count matches: %w", err)
	}
	return n, nil
}

func (w *staffWriter) Replay(ctx context.Context, key string, request []byte) (value.ID, bool, error) {
	var hash []byte
	var id value.ID
	err := w.tx.QueryRow(ctx, `SELECT request_hash, (response #>> '{}')::uuid FROM idempotency
 WHERE key = $1 AND created_at > now() - interval '7 days'`, key).Scan(&hash, &id)
	if errors.Is(err, pgx.ErrNoRows) {
		return value.ID{}, false, nil
	}
	if err != nil {
		return value.ID{}, false, fmt.Errorf("find idempotency key: %w", err)
	}
	if sum := sha256.Sum256(request); !bytes.Equal(hash, sum[:]) {
		return value.ID{}, false, domain.ErrIdempotencyKeyReused
	}
	return id, true, nil
}

func (w *staffWriter) Remember(ctx context.Context, key string, request []byte, id value.ID) error {
	sum := sha256.Sum256(request)
	response, err := json.Marshal(id)
	if err != nil {
		return fmt.Errorf("idempotency response: %w", err)
	}
	tag, err := w.tx.Exec(ctx, `INSERT INTO idempotency (key, request_hash, status_code, response) VALUES ($1,$2,201,$3)
 ON CONFLICT (unit_id, key) DO UPDATE SET request_hash = excluded.request_hash, status_code = excluded.status_code,
 response = excluded.response, created_at = now() WHERE idempotency.created_at <= now() - interval '7 days'`, key, sum[:], response)
	if err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("save idempotency key: key is still live")
	}
	return nil
}

func (w *staffWriter) Audit(ctx context.Context, a application.AuditEntry) error {
	if err := w.store.audit.Record(ctx, w.tx, a); err != nil {
		return fmt.Errorf("audit %s: %w", a.Permission, err)
	}
	return nil
}

func (w *staffWriter) Publish(ctx context.Context, e event.Event) error {
	return event.Publish(ctx, w.tx, "people", e)
}

func mapStaffError(err error) error {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23505" {
		return err
	}
	if strings.HasPrefix(pg.ConstraintName, "staff_assignment") {
		return domain.ErrAssignmentExists
	}
	return domain.ErrStaffExists
}
