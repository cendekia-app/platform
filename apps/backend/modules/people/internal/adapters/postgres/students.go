// Package postgres is people's PostgreSQL adapter: it implements the
// application ports with the SQL in queries.sql under row-level security.
//
// Students carry personal data. Nothing here logs, and no error wraps a name,
// NIS, NISN or NIK. The NIK leaves this package only masked.
package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// Foundations tells the store which foundation a unit belongs to, so a new
// student's foundation_id comes from org and never from the request. The
// module binds it to org.Service.
type Foundations interface {
	FoundationOf(ctx context.Context, unit value.ID) (value.ID, error)
}

// Auditor records one write in the audit log inside the student transaction
// (FR-058). The module binds it to the audit module's contract.
type Auditor interface {
	Record(ctx context.Context, tx pgx.Tx, a application.AuditEntry) error
}

// Numbering hands out the next NIS of series people.nis inside the student
// transaction when the unit has people.nis_auto_number on (FR-026). The module
// binds it to the setting module's contract.
type Numbering interface {
	NextNIS(ctx context.Context, tx pgx.Tx) (nis string, on bool, err error)
}

// StudentStore is the PostgreSQL application.StudentStore.
type StudentStore struct {
	Vault       *Vault
	Quota       entitlement.Service
	pool        *pgxpool.Pool
	foundations Foundations
	audit       Auditor
	numbering   Numbering
}

var _ application.StudentStore = (*StudentStore)(nil)

// NewStudentStore returns a StudentStore backed by people's pool.
func NewStudentStore(pool *pgxpool.Pool, foundations Foundations, audit Auditor, numbering Numbering) *StudentStore {
	return &StudentStore{pool: pool, foundations: foundations, audit: audit, numbering: numbering}
}

// Get implements application.StudentStore.
func (s *StudentStore) Get(ctx context.Context, id value.ID) (domain.Student, error) {
	var out domain.Student
	err := s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		var err error
		out, err = getStudent(ctx, New(tx), unit, id)
		return err
	})
	return out, err
}

// Search implements application.StudentStore. q is a name key, or an NIS or
// NISN prefix when it is all digits. after is the opaque cursor of the
// previous page; next is empty on the last page.
func (s *StudentStore) Search(ctx context.Context, q, after string, limit int32) ([]domain.Student, string, error) {
	return s.SearchStatus(ctx, q, "", after, limit)
}
func (s *StudentStore) SearchStatus(ctx context.Context, q, status, after string, limit int32) ([]domain.Student, string, error) {
	cur, err := readCursor(after)
	if err != nil {
		return nil, "", err
	}
	var (
		page []domain.Student
		next string
	)
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		// One row more than the page says whether another page follows.
		rows, err := New(tx).SearchStudents(ctx, SearchStudentsParams{
			UnitID: unit, FilterStatus: status, Digits: digits(q), Q: q,
			HasCursor: after != "", AfterKey: cur.Key, AfterID: cur.ID, PageSize: limit + 1,
		})
		if err != nil {
			return fmt.Errorf("search students: %w", err)
		}
		more := int32(len(rows)) > limit //nolint:gosec // at most limit+1 rows
		if more {
			rows = rows[:limit]
		}
		page = make([]domain.Student, len(rows))
		for i, r := range rows {
			page[i] = studentRow(r)
		}
		if more {
			last := rows[len(rows)-1]
			next = writeCursor(cursor{Key: last.NameKey, ID: last.ID})
		}
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	return page, next, nil
}

// Write implements application.StudentStore: one transaction holding the
// unit's student advisory lock.
func (s *StudentStore) Write(ctx context.Context, fn func(application.StudentWriter) error) error {
	return s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		q := New(tx)
		if err := q.LockStudents(ctx, "people.student:"+unit.String()); err != nil {
			return fmt.Errorf("lock students: %w", err)
		}
		return fn(&writer{store: s, tx: tx, q: q, unit: unit, subject: subject(ctx)})
	})
}

// inTx runs fn in a transaction scoped to the request's unit and commits when
// fn succeeds.
func (s *StudentStore) inTx(ctx context.Context, fn func(pgx.Tx, value.ID) error) error {
	scope, ok := tenancy.From(ctx)
	if !ok {
		return db.ErrNoUnit
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("people: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // a no-op after Commit
	if err := db.ScopeTx(ctx, tx); err != nil {
		return err
	}
	if err := fn(tx, scope.Unit); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("people: commit: %w", mapError(err))
	}
	return nil
}

// writer is application.StudentWriter inside one locked transaction.
type writer struct {
	store *StudentStore
	tx    pgx.Tx
	q     *Queries
	unit  value.ID
	// subject is who records a status entry: the scope's signed-in subject.
	subject string
}

func (w *writer) Get(ctx context.Context, id value.ID) (domain.Student, error) {
	return getStudent(ctx, w.q, w.unit, id)
}

// NIKDigest reads the stored NIK's digest for an edit's equality check; the
// NIK itself stays sealed.
func (w *writer) NIKDigest(ctx context.Context, id value.ID) ([]byte, error) {
	digest, err := w.q.StudentNIKDigest(ctx, StudentNIKDigestParams{UnitID: w.unit, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read NIK digest: %w", err)
	}
	return digest, nil
}

func (w *writer) DuplicateCandidates(ctx context.Context, nameKey string, birthDate domain.Day) ([]value.ID, error) {
	ids, err := w.q.DuplicateCandidates(ctx, DuplicateCandidatesParams{
		UnitID: w.unit, NameKey: nameKey, BirthDate: db.RequiredDate(birthDate),
	})
	if err != nil {
		return nil, fmt.Errorf("find possible duplicates: %w", err)
	}
	return ids, nil
}

func (w *writer) NextNIS(ctx context.Context) (string, bool, error) {
	nis, on, err := w.store.numbering.NextNIS(ctx, w.tx)
	if err != nil {
		return "", false, fmt.Errorf("next NIS: %w", err)
	}
	return nis, on, nil
}

func (w *writer) Insert(ctx context.Context, s domain.Student, nik *application.SealedNIK, first domain.StatusEntry) (value.ID, error) {
	foundation, err := w.store.foundations.FoundationOf(ctx, w.unit)
	if err != nil {
		return value.ID{}, fmt.Errorf("foundation of unit: %w", err)
	}
	p := InsertStudentParams{
		CreatedAt: pgtype.Timestamptz{Time: s.CreatedAt, Valid: true},
		ID:        s.ID, FoundationID: foundation, FullName: s.FullName, NameKey: s.NameKey,
		Gender: string(s.Gender), BirthDate: db.RequiredDate(s.BirthDate), BirthPlace: text(s.BirthPlace),
		Nis: text(s.NIS), Nisn: text(s.NISN), Address: text(s.Address),
		AdmissionKind: string(s.Admission.Kind), OriginSchoolName: text(s.Admission.OriginSchoolName),
		OriginNpsn: text(s.Admission.OriginNPSN), Status: string(s.Status), StatusSince: db.RequiredDate(s.StatusSince),
		Version: s.Version,
	}
	if nik != nil {
		p.NikCiphertext, p.NikDigest = nik.Ciphertext, nik.Digest
		p.NikKeyVersion = pgtype.Int2{Int16: nik.KeyVersion, Valid: true}
		p.NikLastFour = text(nik.LastFour)
	}
	if err := w.q.InsertStudent(ctx, p); err != nil {
		return value.ID{}, fmt.Errorf("insert student: %w", mapError(err))
	}
	return w.AppendStatus(ctx, s.ID, first)
}

func (w *writer) Update(ctx context.Context, s domain.Student, previous int32, nik application.NIKChange) error {
	n, err := w.q.UpdateStudent(ctx, UpdateStudentParams{
		FullName: s.FullName, NameKey: s.NameKey, Gender: string(s.Gender), BirthDate: db.RequiredDate(s.BirthDate),
		BirthPlace: text(s.BirthPlace), Nis: text(s.NIS), Nisn: text(s.NISN), Address: text(s.Address),
		OriginSchoolName: text(s.Admission.OriginSchoolName), OriginNpsn: text(s.Admission.OriginNPSN),
		Status: string(s.Status), StatusSince: db.RequiredDate(s.StatusSince), Version: s.Version,
		UnitID: w.unit, ID: s.ID, Previous: previous,
	})
	if err != nil {
		return fmt.Errorf("update student: %w", mapError(err))
	}
	if n == 0 {
		return domain.ErrVersionMismatch
	}
	if !nik.Changed {
		return nil
	}
	p := SetStudentNIKParams{UnitID: w.unit, ID: s.ID}
	if nik.New != nil {
		p.NikCiphertext, p.NikDigest = nik.New.Ciphertext, nik.New.Digest
		p.NikKeyVersion = pgtype.Int2{Int16: nik.New.KeyVersion, Valid: true}
		p.NikLastFour = text(nik.New.LastFour)
	}
	if err := w.q.SetStudentNIK(ctx, p); err != nil {
		return fmt.Errorf("set student NIK: %w", err)
	}
	return nil
}

func (w *writer) AppendStatus(ctx context.Context, studentID value.ID, e domain.StatusEntry) (value.ID, error) {
	id := value.NewID()
	err := w.q.InsertStatusEntry(ctx, InsertStatusEntryParams{
		ID: id, StudentID: studentID, Event: string(e.Event), FromStatus: text(string(e.From)),
		ToStatus: string(e.To), EffectiveOn: db.RequiredDate(e.EffectiveOn), WithdrawalReason: text(string(e.WithdrawalReason)),
		RecordedBy: w.subject, Note: text(e.Note),
	})
	if err != nil {
		return value.ID{}, fmt.Errorf("insert status entry: %w", err)
	}
	if err := w.q.RefreshStudentTotal(ctx); err != nil {
		return value.ID{}, fmt.Errorf("refresh student total: %w", err)
	}
	return id, nil
}

func (w *writer) Audit(ctx context.Context, a application.AuditEntry) error {
	if err := w.store.audit.Record(ctx, w.tx, a); err != nil {
		return fmt.Errorf("audit %s: %w", a.Permission, err)
	}
	return nil
}

func (w *writer) Publish(ctx context.Context, e event.Event) error {
	return event.Publish(ctx, w.tx, "people", e)
}

func (w *writer) Replay(ctx context.Context, key string, request []byte) (domain.Student, bool, error) {
	row, err := w.q.FindKey(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Student{}, false, nil
	}
	if err != nil {
		return domain.Student{}, false, fmt.Errorf("find idempotency key: %w", err)
	}
	hash := sha256.Sum256(request)
	if !bytes.Equal(row.RequestHash, hash[:]) {
		return domain.Student{}, false, domain.ErrIdempotencyKeyReused
	}
	var c created
	if err := json.Unmarshal(row.Response, &c); err != nil {
		return domain.Student{}, false, fmt.Errorf("read idempotency response: %w", err)
	}
	s, err := c.student()
	if err != nil {
		return domain.Student{}, false, fmt.Errorf("read idempotency response: %w", err)
	}
	return s, true, nil
}

func (w *writer) Remember(ctx context.Context, key string, request []byte, s domain.Student) error {
	hash := sha256.Sum256(request)
	response, err := json.Marshal(snapshot(s))
	if err != nil {
		return fmt.Errorf("idempotency response: %w", err)
	}
	n, err := w.q.SaveKey(ctx, SaveKeyParams{Key: key, RequestHash: hash[:], StatusCode: 201, Response: response})
	if err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	if n == 0 {
		// Replay found no live row under the same lock, so a live one here
		// means another writer got past the lock.
		return errors.New("save idempotency key: key is still live")
	}
	return nil
}

// created is the stored response of a create request: the student as that
// request returned it, with the NIK masked, so a replay answers the same even
// after the student has changed and the store never keeps a plain NIK.
type created struct {
	PendingNISN      bool       `json:"pendingNisn,omitempty"`
	PendingNIK       bool       `json:"pendingNik,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	ID               value.ID   `json:"id"`
	FullName         string     `json:"fullName"`
	NameKey          string     `json:"nameKey"`
	Gender           string     `json:"gender"`
	BirthDate        value.Date `json:"birthDate"`
	BirthPlace       string     `json:"birthPlace,omitempty"`
	NIS              string     `json:"nis,omitempty"`
	NISN             string     `json:"nisn,omitempty"`
	MaskedNIK        string     `json:"maskedNik,omitempty"`
	Address          string     `json:"address,omitempty"`
	AdmissionKind    string     `json:"admissionKind"`
	OriginSchoolName string     `json:"originSchoolName,omitempty"`
	OriginNPSN       string     `json:"originNpsn,omitempty"`
	Status           string     `json:"status"`
	StatusSince      value.Date `json:"statusSince"`
	Version          int32      `json:"version"`
}

func snapshot(s domain.Student) created {
	return created{
		PendingNISN: s.PendingNISN, PendingNIK: s.PendingNIK,
		CreatedAt: s.CreatedAt,
		ID:        s.ID, FullName: s.FullName, NameKey: s.NameKey, Gender: string(s.Gender),
		BirthDate: studentDate(s.BirthDate), BirthPlace: s.BirthPlace, NIS: s.NIS, NISN: s.NISN,
		MaskedNIK: domain.MaskNIK(s.NIK), Address: s.Address, AdmissionKind: string(s.Admission.Kind),
		OriginSchoolName: s.Admission.OriginSchoolName, OriginNPSN: s.Admission.OriginNPSN,
		Status: string(s.Status), StatusSince: studentDate(s.StatusSince), Version: s.Version,
	}
}

func (c created) student() (domain.Student, error) {
	birth, ferr := domain.ParseDay(c.BirthDate, "birthDate")
	if ferr != nil {
		return domain.Student{}, ferr
	}
	since, ferr := domain.ParseDay(c.StatusSince, "statusSince")
	if ferr != nil {
		return domain.Student{}, ferr
	}
	return domain.Student{
		PendingNISN: c.PendingNISN, PendingNIK: c.PendingNIK, ID: c.ID, CreatedAt: c.CreatedAt, FullName: c.FullName, NameKey: c.NameKey, Gender: domain.Gender(c.Gender),
		BirthDate: birth, BirthPlace: c.BirthPlace, NIS: c.NIS, NISN: c.NISN, NIK: c.MaskedNIK,
		Address: c.Address,
		Admission: domain.Admission{
			Kind: domain.AdmissionKind(c.AdmissionKind), OriginSchoolName: c.OriginSchoolName, OriginNPSN: c.OriginNPSN,
		},
		Status: domain.StudentStatus(c.Status), StatusSince: since, Version: c.Version,
	}, nil
}

func getStudent(ctx context.Context, q *Queries, unit, id value.ID) (domain.Student, error) {
	r, err := q.Student(ctx, StudentParams{UnitID: unit, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Student{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Student{}, fmt.Errorf("read student: %w", err)
	}
	pending, err := q.PendingIdentifiers(ctx, PendingIdentifiersParams{UnitID: unit, EntityID: id})
	if err != nil {
		return domain.Student{}, fmt.Errorf("identifier review status: %w", err)
	}
	student := studentRow(SearchStudentsRow(r))
	student.PendingNISN = slices.Contains(pending, "nisn")
	student.PendingNIK = slices.Contains(pending, "nik")
	return student, nil
}

// studentRow maps a read row. The NIK comes back masked from its last four
// digits; the ciphertext is never read here.
func studentRow(r SearchStudentsRow) domain.Student {
	s := domain.Student{
		ID: r.ID, CreatedAt: r.CreatedAt.Time.UTC(), FullName: r.FullName, NameKey: r.NameKey, Gender: domain.Gender(r.Gender),
		BirthDate: db.ReadDate(r.BirthDate), BirthPlace: r.BirthPlace.String, NIS: r.Nis.String, NISN: r.Nisn.String,
		Address: r.Address.String,
		Admission: domain.Admission{
			Kind:             domain.AdmissionKind(r.AdmissionKind),
			OriginSchoolName: r.OriginSchoolName.String, OriginNPSN: r.OriginNpsn.String,
		},
		Status: domain.StudentStatus(r.Status), StatusSince: db.ReadDate(r.StatusSince), Version: r.Version,
	}
	if r.SourceUnitID.Valid {
		s.SourceUnit = new(value.ID(r.SourceUnitID.Bytes))
	}
	if r.NikLastFour.Valid {
		s.NIK = strings.Repeat("*", 12) + r.NikLastFour.String
	}
	return s
}

// cursor is the last row of a page: its name key and id, the list's order.
type cursor struct {
	Key string   `json:"k"`
	ID  value.ID `json:"i"`
}

func writeCursor(c cursor) string {
	raw, _ := json.Marshal(c) //nolint:errchkjson // a string and a UUID always encode
	return base64.RawURLEncoding.EncodeToString(raw)
}

func readCursor(s string) (cursor, error) {
	if s == "" {
		return cursor{}, nil
	}
	bad := &domain.ValidationError{Fields: []*domain.FieldError{{
		Location: "query.cursor", Message: "Penanda halaman tidak dikenali, muat ulang daftar",
	}}}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cursor{}, bad
	}
	var c cursor
	if err := json.Unmarshal(raw, &c); err != nil || c.ID == (value.ID{}) {
		return cursor{}, bad
	}
	return c, nil
}

// digits reports whether q is a number search: NIS and NISN prefixes, not a name.
func digits(q string) bool {
	if q == "" {
		return false
	}
	for _, r := range q {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// subject is the scope's signed-in subject, which inTx has already checked.
func subject(ctx context.Context) string {
	scope, _ := tenancy.From(ctx)
	return scope.Subject
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// Student snapshots treat the zero time (0001-01-01) as a missing date.
func studentDate(d value.Date) value.Date {
	if d.MidnightUTC().IsZero() {
		return value.Date{}
	}
	return d
}

// mapError turns the constraints that back the domain rules into their errors,
// for a writer that slips past the use case's check.
func mapError(err error) error {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23505" {
		return err
	}
	switch pg.ConstraintName {
	case "student_nisn_unique":
		return domain.ErrDuplicateNISN
	case "student_nis_unique":
		return domain.ErrDuplicateNIS
	}
	return err
}
