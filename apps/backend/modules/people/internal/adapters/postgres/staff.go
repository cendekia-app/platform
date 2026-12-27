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
 coalesce(s.email,''), coalesce(s.nik_last_four,''), s.version`

// activeAssignment is the assignment test for a unit that may read contact details and edit the shared identity: not
// ended on the school calendar day in Jakarta. It matches the staff_edit policy.
const activeAssignment = `(a.ends_on IS NULL OR a.ends_on >= (now() AT TIME ZONE 'Asia/Jakarta')::date)`

func scanStaff(row pgx.Row) (domain.Staff, error) {
	var s domain.Staff
	var gender string
	err := row.Scan(&s.ID, &s.FullName, &s.NameKey, &gender, &s.NIP, &s.NUPTK, &s.Email, &s.NIKLastFour, &s.Version)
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

// getStaff reads one staff member for a unit that holds an active assignment, with the contact details sealed in the row.
func (s *StaffStore) getStaff(ctx context.Context, tx pgx.Tx, unit, id value.ID, lock bool) (domain.Staff, error) {
	suffix := ""
	if lock {
		suffix = " FOR UPDATE OF s"
	}
	var registrar value.ID
	var phone []byte
	var phoneVersion *int16
	row := tx.QueryRow(ctx, `SELECT `+staffColumns+`, s.unit_id, s.phone_ciphertext, s.phone_key_version FROM staff s WHERE s.id = $1
 AND EXISTS (SELECT 1 FROM staff_assignment a WHERE a.staff_id = s.id AND a.unit_id = $2 AND `+activeAssignment+`)`+suffix, id, unit)
	var st domain.Staff
	var gender string
	err := row.Scan(&st.ID, &st.FullName, &st.NameKey, &gender, &st.NIP, &st.NUPTK, &st.Email, &st.NIKLastFour, &st.Version,
		&registrar, &phone, &phoneVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Staff{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Staff{}, fmt.Errorf("scan staff: %w", err)
	}
	st.Gender = domain.Gender(gender)
	if phoneVersion != nil {
		if st.Phone, err = s.Vault.open(*phoneVersion, phone, staffPhonePurpose(registrar, id)); err != nil {
			return domain.Staff{}, err
		}
	}
	list := []domain.Staff{st}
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
		out, err = s.getStaff(ctx, tx, unit, id, false)
		return err
	})
	return out, err
}

// Names maps staff who have or had an assignment in the unit to their full names.
func (s *StaffStore) Names(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	names := make(map[value.ID]string, len(ids))
	err := s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		rows, err := tx.Query(ctx, `SELECT s.id, s.full_name FROM staff s WHERE s.id = ANY($1)
 AND EXISTS (SELECT 1 FROM staff_assignment a WHERE a.staff_id = s.id AND a.unit_id = $2)`, ids, unit)
		if err != nil {
			return fmt.Errorf("read staff names: %w", err)
		}
		var id value.ID
		var name string
		if _, err := pgx.ForEachRow(rows, []any{&id, &name}, func() error { names[id] = name; return nil }); err != nil {
			return fmt.Errorf("read staff names: %w", err)
		}
		return nil
	})
	return names, err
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

// Attempt implements application.StaffStore. One advisory lock per unit serializes the count and the insert, so
// concurrent probes cannot pass the limit together.
func (s *StaffStore) Attempt(ctx context.Context, a application.Attempts, check, record bool) error {
	return s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('people.staff_attempt:' || $1::text, 0))`, unit); err != nil {
			return fmt.Errorf("lock staff attempts: %w", err)
		}
		if check {
			var mine, all int
			if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE subject = $2), count(*) FROM staff_attempt
 WHERE unit_id = $1 AND created_at > $3`, unit, a.Subject, a.Since).Scan(&mine, &all); err != nil {
				return fmt.Errorf("count staff attempts: %w", err)
			}
			if mine >= a.PerSubject || all >= a.PerUnit {
				return application.ErrRateLimited
			}
		}
		if record {
			if _, err := tx.Exec(ctx, `INSERT INTO staff_attempt (id, subject) VALUES ($1, $2)`, value.NewID(), a.Subject); err != nil {
				return fmt.Errorf("record staff attempt: %w", err)
			}
		}
		return nil
	})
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
	return w.store.getStaff(ctx, w.tx, w.unit, id, true)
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

func (w *staffWriter) Insert(ctx context.Context, s domain.Staff, nik string) error {
	var nikSeal, phoneSeal sealed
	var lastFour any
	var err error
	if nik != "" {
		if nikSeal, err = w.store.Vault.sealStaff("", staffNIKPurpose(w.unit, s.ID), nik); err != nil {
			return fmt.Errorf("seal staff nik: %w", err)
		}
		lastFour = s.NIKLastFour
	}
	if s.Phone != "" {
		if phoneSeal, err = w.store.Vault.sealStaff("staff.phone:", staffPhonePurpose(w.unit, s.ID), s.Phone); err != nil {
			return fmt.Errorf("seal staff phone: %w", err)
		}
	}
	if _, err := w.tx.Exec(ctx, `INSERT INTO staff (id, full_name, name_key, gender, nik_ciphertext, nik_key_version, nik_digest,
 nik_last_four, nip, nuptk, email, phone_ciphertext, phone_key_version, phone_digest)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		s.ID, s.FullName, s.NameKey, string(s.Gender), nikSeal.ciphertext, nilIf(nikSeal.version), nikSeal.digest, lastFour,
		nilIfEmpty(s.NIP), nilIfEmpty(s.NUPTK), nilIfEmpty(s.Email), phoneSeal.ciphertext, nilIf(phoneSeal.version), phoneSeal.digest); err != nil {
		return mapStaffError(err)
	}
	return w.AddAssignment(ctx, s.ID, s.Assignments[0])
}

// nilIf stores a zero key version as NULL.
func nilIf(version int16) any {
	if version == 0 {
		return nil
	}
	return version
}

func (w *staffWriter) Update(ctx context.Context, s domain.Staff, previous int32, nik application.StaffNIKChange) error {
	// Sealed values stay bound to the unit that registered the staff member, whichever assigned unit edits them.
	var registrar value.ID
	if err := w.tx.QueryRow(ctx, `SELECT unit_id FROM staff WHERE id = $1`, s.ID).Scan(&registrar); err != nil {
		return fmt.Errorf("find registering unit: %w", err)
	}
	var nikSeal, phoneSeal sealed
	var lastFour any
	var err error
	if nik.Changed && nik.New != "" {
		if nikSeal, err = w.store.Vault.sealStaff("", staffNIKPurpose(registrar, s.ID), nik.New); err != nil {
			return fmt.Errorf("seal staff nik: %w", err)
		}
		lastFour = s.NIKLastFour
	}
	if s.Phone != "" {
		if phoneSeal, err = w.store.Vault.sealStaff("staff.phone:", staffPhonePurpose(registrar, s.ID), s.Phone); err != nil {
			return fmt.Errorf("seal staff phone: %w", err)
		}
	}
	tag, err := w.tx.Exec(ctx, `UPDATE staff SET version = $3, full_name = $4, name_key = $5, gender = $6, nip = $7, nuptk = $8,
 email = $9, email_bounced_at = CASE WHEN email IS DISTINCT FROM $9 THEN NULL ELSE email_bounced_at END,
 email_bounce_kind = CASE WHEN email IS DISTINCT FROM $9 THEN NULL ELSE email_bounce_kind END,
 phone_ciphertext = $10, phone_key_version = $11, phone_digest = $12, updated_at = now(),
 nik_ciphertext = CASE WHEN $13 THEN $14 ELSE nik_ciphertext END, nik_key_version = CASE WHEN $13 THEN $15 ELSE nik_key_version END,
 nik_digest = CASE WHEN $13 THEN $16 ELSE nik_digest END, nik_last_four = CASE WHEN $13 THEN $17 ELSE nik_last_four END
 WHERE id = $1 AND version = $2`, s.ID, previous, s.Version, s.FullName, s.NameKey, string(s.Gender), nilIfEmpty(s.NIP),
		nilIfEmpty(s.NUPTK), nilIfEmpty(s.Email), phoneSeal.ciphertext, nilIf(phoneSeal.version), phoneSeal.digest,
		nik.Changed, nikSeal.ciphertext, nilIf(nikSeal.version), nikSeal.digest, lastFour)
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
	err := w.tx.QueryRow(ctx, `DELETE FROM staff_match WHERE token_digest = $1 AND subject = $2 AND expires_at > $3 RETURNING staff_id`,
		digest, subject, now).Scan(&staff)
	if errors.Is(err, pgx.ErrNoRows) {
		return value.ID{}, domain.ErrMatchTokenInvalid
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("redeem match token: %w", err)
	}
	return staff, nil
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
		return application.ErrKeyInFlight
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

// VerifyOfficial binds national identifiers to the last confirmed candidate of the linked staff member.
func (s *StaffStore) VerifyOfficial(ctx context.Context, tx pgx.Tx, staff *value.ID, kind, number string, evidence *value.ID) (bool, error) {
	var assigned bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM people.staff s
 JOIN people.staff_assignment a ON a.staff_id=s.id
 WHERE s.id=$1 AND a.unit_id=tenancy.current_unit() AND `+activeAssignment+`
 AND CASE $2::text WHEN 'nip' THEN s.nip=$3 WHEN 'nuptk' THEN s.nuptk=$3 ELSE true END)`, staff, kind, number).Scan(&assigned)
	if err != nil {
		return false, fmt.Errorf("check staff assignment: %w", err)
	}
	if !assigned || kind != "nip" && kind != "nuptk" {
		return assigned, nil
	}
	var candidate value.ID
	var version int16
	var ciphertext []byte
	err = tx.QueryRow(ctx, `WITH latest AS (
 SELECT id,key_version,ciphertext FROM people.identifier_candidate
 WHERE unit_id=tenancy.current_unit() AND entity_kind='staff' AND entity_id=$1 AND namespace=$2
 ORDER BY version DESC LIMIT 1)
 SELECT c.id,c.key_version,c.ciphertext FROM latest c JOIN LATERAL (
 SELECT id,outcome,issuer_source FROM people.identifier_check
 WHERE unit_id=tenancy.current_unit() AND candidate_id=c.id ORDER BY recorded_at DESC,id DESC LIMIT 1
 ) k ON true WHERE c.ciphertext IS NOT NULL AND k.id=$3 AND k.outcome='confirmed'
 AND k.issuer_source=CASE WHEN $2='nip' THEN 'bkn' ELSE 'education_authority' END`, staff, kind, evidence).Scan(&candidate, &version, &ciphertext)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("verify official evidence: %w", err)
	}
	raw, err := s.Vault.open(version, ciphertext, candidate.String())
	return raw == number, err
}
