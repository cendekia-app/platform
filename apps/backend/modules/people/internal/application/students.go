package application

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// Permissions the student writes are audited under (spec 0005).
const (
	PermStudentCreate = "people.student.create"
	PermStudentUpdate = "people.student.update"
	PermStudentStatus = "people.student.status"
)

// Students holds the student use cases (FR-022 to FR-028, FR-034, FR-036).
type Students struct {
	store  StudentStore
	sealer NIKSealer
	quota  StudentQuota
	events Events
	clock  value.Clock
}

// NewStudents returns the student use cases.
func NewStudents(store StudentStore, sealer NIKSealer, quota StudentQuota, events Events, clock value.Clock) *Students {
	return &Students{store: store, sealer: sealer, quota: quota, events: events, clock: clock}
}

// CreateStudent is an operator's new student.
type CreateStudent struct {
	Intake                       *Intake `json:",omitempty"`
	Key                          string  // Idempotency-Key
	Input                        domain.StudentInput
	AcknowledgePossibleDuplicate bool
}

// request is the fingerprint the idempotency key binds: a SHA-256 of the
// command with the NIK replaced by its keyed digest, so the idempotency table
// never holds a NIK in any reversible form.
func (c CreateStudent) request(nik *SealedNIK) ([]byte, error) {
	c.Key = ""
	c.Input.NIK = ""
	if nik != nil {
		c.Input.NIK = hex.EncodeToString(nik.Digest)
	}
	b, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("student request: %w", err)
	}
	sum := sha256.Sum256(b)
	return sum[:], nil
}

// Create records an active student with its first status entry, publishes
// people.student_created and audits the write, all in one transaction
// (FR-022 to FR-027, FR-058). It returns the student with the NIK masked.
// Retrying with the same key returns the current student.
func (u *Students) Create(ctx context.Context, c CreateStudent) (domain.Student, error) {
	now := u.clock.Now()
	today := value.DayOf(now)
	s, first, err := domain.NewStudent(c.Input, today)
	if err != nil {
		return domain.Student{}, err
	}
	s.ID = value.NewID()
	var nik *SealedNIK
	if s.NIK != "" {
		sealed, err := u.sealer.Seal(ctx, s.ID, s.NIK)
		if err != nil {
			return domain.Student{}, fmt.Errorf("seal NIK: %w", err)
		}
		nik = &sealed
	}
	req, err := c.request(nik)
	if err != nil {
		return domain.Student{}, err
	}

	var out domain.Student
	err = u.store.Write(ctx, func(w StudentWriter) error {
		created, found, err := w.Replay(ctx, c.Key, req)
		if err != nil {
			return err
		}
		if found {
			out = created
			return nil
		}
		if out, err = u.insert(ctx, w, c, s, nik, first, now); err != nil {
			return err
		}
		return w.Remember(ctx, c.Key, req, out)
	})
	if err != nil {
		return domain.Student{}, fmt.Errorf("create student: %w", err)
	}
	return out, nil
}

// insert runs a new create inside its transaction: the duplicate check, the
// quota, the NIS, the rows, the event and the audit. It returns the student
// as the create response shows it, with the NIK masked.
func (u *Students) insert(ctx context.Context, w StudentWriter, c CreateStudent,
	s domain.Student, nik *SealedNIK, first domain.StatusEntry, now time.Time,
) (domain.Student, error) {
	today := value.DayOf(now)
	if err := u.prepare(ctx, w, &s, c.AcknowledgePossibleDuplicate, today); err != nil {
		return domain.Student{}, err
	}

	s.CreatedAt = now.UTC().Truncate(time.Microsecond)
	if c.Intake != nil {
		verified, err := review(ctx, w, s.ID, *c.Intake, Identifiers{NISN: &s.NISN, NIK: &s.NIK, Origin: &s.Admission.OriginNPSN}, today)
		if err != nil {
			return domain.Student{}, err
		}
		if verified.NISN == nil {
			s.PendingNISN = true
			s.NISN = ""
		}
		if verified.NIK == nil {
			s.PendingNIK = true
			s.NIK = ""
			nik = nil
		}
	}
	if _, err := w.Insert(ctx, s, nik, first); err != nil {
		return domain.Student{}, err
	}
	e, err := u.events.StudentCreated(ctx, s, string(s.Admission.Kind), now)
	if err != nil {
		return domain.Student{}, err
	}
	if err := w.Publish(ctx, e); err != nil {
		return domain.Student{}, err
	}
	if err := w.Audit(ctx, AuditEntry{Permission: PermStudentCreate, TargetID: s.ID, Changes: created(s)}); err != nil {
		return domain.Student{}, err
	}
	s.NIK = domain.MaskNIK(s.NIK)
	return s, nil
}

// Get returns one student of the unit.
func (u *Students) Get(ctx context.Context, id value.ID) (domain.Student, error) {
	s, err := u.store.Get(ctx, id)
	if err != nil {
		return domain.Student{}, fmt.Errorf("get student: %w", err)
	}
	return s, nil
}

// MaxPage is the largest page a student list returns.
const MaxPage = 200

// List searches the unit's students (FR-036).
func (u *Students) List(ctx context.Context, q, after string, limit int32) ([]domain.Student, string, error) {
	limit = min(max(limit, 1), MaxPage)
	page, next, err := u.store.Search(ctx, domain.NameKey(q), after, limit)
	if err != nil {
		return nil, "", fmt.Errorf("list students: %w", err)
	}
	return page, next, nil
}

// Edit saves an active student's changed fields at the caller's version and
// audits old and new values (FR-028, FR-058).
func (u *Students) Edit(ctx context.Context, id value.ID, p domain.StudentPatch, version int32) (domain.Student, error) {
	return u.EditReviewed(ctx, id, p, version, nil)
}

func (u *Students) EditReviewed(ctx context.Context, id value.ID, p domain.StudentPatch, version int32, intake *Intake) (domain.Student, error) {
	today := value.DayOf(u.clock.Now())
	var out domain.Student
	err := u.store.Write(ctx, func(w StudentWriter) error {
		s, err := w.Get(ctx, id)
		if err != nil {
			return err
		}
		previous, oldNIK := s.Version, s.NIK
		reviewed := intake.hasChanges(p)
		if reviewed {
			intake.markPending(&s, p)
		}
		p, err = checkedEdit(ctx, w, s, p, version, intake, today)
		if err != nil {
			return err
		}
		if p.NIK, err = u.unchangedNIK(ctx, w, id, p.NIK); err != nil {
			return err
		}
		changes, err := s.Edit(p, version, today)
		if err == nil && reviewed {
			if changes == nil {
				s.Version++
			}
			changes = append(changes, domain.Change{Field: "identityChecks", New: "recorded"})
		}
		if err != nil || changes == nil {
			out = s
			return err
		}
		var nik NIKChange
		if s.NIK != oldNIK {
			nik.Changed = true
			if s.NIK != "" {
				sealed, err := u.sealer.Seal(ctx, s.ID, s.NIK)
				if err != nil {
					return fmt.Errorf("seal NIK: %w", err)
				}
				nik.New = &sealed
			}
		}
		if err := w.Update(ctx, s, previous, nik); err != nil {
			return err
		}
		s.NIK = domain.MaskNIK(s.NIK)
		out = s
		return w.Audit(ctx, AuditEntry{Permission: PermStudentUpdate, TargetID: s.ID, Changes: changes})
	})
	if err != nil {
		return domain.Student{}, fmt.Errorf("edit student: %w", err)
	}
	return out, nil
}

// unchangedNIK drops a patched NIK that equals the stored one. Reads carry
// the NIK masked, so only the keyed digest can tell an unchanged NIK from a
// new NIK with the same last four digits.
func (u *Students) unchangedNIK(ctx context.Context, w StudentWriter, id value.ID, patched *string) (*string, error) {
	if patched == nil {
		return nil, nil
	}
	nik, invalid := domain.NIK(*patched, "body.nik")
	if valid := invalid == nil && nik != ""; !valid {
		return patched, nil // Edit reports the invalid value or clears the NIK
	}
	stored, err := w.NIKDigest(ctx, id)
	if err != nil || stored == nil {
		return patched, err
	}
	digest, err := u.sealer.Digest(nik)
	if err != nil {
		return nil, fmt.Errorf("digest NIK: %w", err)
	}
	if hmac.Equal(stored, digest) {
		return nil, nil
	}
	return patched, nil
}

// Graduate marks an active student graduated (FR-034).
func (u *Students) Graduate(ctx context.Context, id value.ID, effectiveOn value.Date, version int32) (domain.Student, error) {
	return u.changeStatus(ctx, id, version, func(s *domain.Student) (domain.StatusEntry, error) {
		return s.Graduate(effectiveOn)
	})
}

// Withdraw marks an active student withdrawn for a reason (FR-034).
func (u *Students) Withdraw(ctx context.Context, id value.ID, effectiveOn value.Date, reason string, version int32, note ...string) (domain.Student, error) {
	return u.changeStatus(ctx, id, version, func(s *domain.Student) (domain.StatusEntry, error) {
		entry, err := s.Withdraw(effectiveOn, reason)
		if len(note) > 0 {
			entry.Note = note[0]
		}
		return entry, err
	})
}

func (u *Students) changeStatus(ctx context.Context, id value.ID, version int32, change func(*domain.Student) (domain.StatusEntry, error)) (domain.Student, error) {
	var out domain.Student
	err := u.store.Write(ctx, func(w StudentWriter) error {
		s, err := w.Get(ctx, id)
		if err != nil {
			return err
		}
		if s.Version != version {
			return domain.ErrVersionMismatch
		}
		out, _, err = u.recordStatus(ctx, w, s, change)
		return err
	})
	if err != nil {
		return domain.Student{}, fmt.Errorf("change student status: %w", err)
	}
	return out, nil
}

// recordStatus stores one status change with its history entry, event and audit record.
func (u *Students) recordStatus(ctx context.Context, w StudentWriter, s domain.Student, change func(*domain.Student) (domain.StatusEntry, error)) (domain.Student, value.ID, error) {
	previous, from := s.Version, s.Status
	entry, err := change(&s)
	if err != nil {
		return s, value.ID{}, err
	}
	if err := w.Update(ctx, s, previous, NIKChange{}); err != nil {
		return s, value.ID{}, err
	}
	id, err := w.AppendStatus(ctx, s.ID, entry)
	if err != nil {
		return s, id, err
	}
	e, err := u.events.StudentStatusChanged(ctx, s, entry, id, u.clock.Now())
	if err != nil {
		return s, id, err
	}
	if err := w.Publish(ctx, e); err != nil {
		return s, id, err
	}
	return s, id, w.Audit(ctx, AuditEntry{Permission: PermStudentStatus, TargetID: s.ID, Changes: []domain.Change{
		{Field: "status", Old: string(from), New: string(s.Status)},
	}})
}

// Graduation is one pupil's graduation decided by the school's year rollover (0028).
type Graduation struct {
	StudentID value.ID
	On        value.Date
}

// RolloverStudent is the little a year rollover shows of a student.
type RolloverStudent struct {
	ID            value.ID
	FullName, NIS string
	Since         value.Date // the day the current status began
}

// GraduateIn records the graduations inside another module's transaction and returns their status entries in order.
func (u *Students) GraduateIn(ctx context.Context, w StudentWriter, in []Graduation) ([]value.ID, error) {
	entries := make([]value.ID, len(in))
	for i, g := range in {
		s, err := w.Get(ctx, g.StudentID)
		if err != nil {
			return nil, err
		}
		if _, entries[i], err = u.recordStatus(ctx, w, s, func(s *domain.Student) (domain.StatusEntry, error) { return s.Graduate(g.On) }); err != nil {
			return nil, fmt.Errorf("graduate student: %w", err)
		}
	}
	return entries, nil
}

// created lists a new student's recorded fields for the audit entry, with the
// NIK masked.
func created(s domain.Student) []domain.Change {
	var changes []domain.Change
	add := func(field, v string) {
		if v != "" {
			changes = append(changes, domain.Change{Field: field, New: v})
		}
	}
	add("fullName", s.FullName)
	add("gender", string(s.Gender))
	add("birthDate", s.BirthDate.String())
	add("birthPlace", s.BirthPlace)
	add("nis", s.NIS)
	add("nisn", s.NISN)
	add("nik", domain.MaskNIK(s.NIK))
	add("address", s.Address)
	return changes
}

// IsPossibleDuplicate reports whether err asks the operator to acknowledge a
// possible duplicate, and returns the candidates.
func IsPossibleDuplicate(err error) ([]value.ID, bool) {
	var dup *domain.PossibleDuplicateError
	if errors.As(err, &dup) {
		return dup.CandidateIDs, true
	}
	return nil, false
}

func (u *Students) prepare(ctx context.Context, w StudentWriter, s *domain.Student, acknowledged bool, today value.Date) error {
	if !acknowledged {
		candidates, err := w.DuplicateCandidates(ctx, s.NameKey, s.BirthDate)
		if err != nil {
			return err
		}
		if err := domain.NewPossibleDuplicate(candidates); err != nil {
			return err
		}
	}
	quota := u.quota
	if quota == nil {
		quota, _ = w.(StudentQuota)
	}
	if quota == nil {
		return ErrUnavailable
	}
	if err := quota.Admit(ctx, 1, today); err != nil {
		return err
	}
	if s.NIS == "" {
		nis, on, err := w.NextNIS(ctx)
		if err != nil {
			return err
		}
		if on {
			s.NIS = nis
		}
	}
	return nil
}

func (i *Intake) hasChanges(p domain.StudentPatch) bool {
	return i != nil && (len(i.Checks) > 0 || p.NISN != nil || p.NIK != nil)
}

func (i *Intake) markPending(s *domain.Student, p domain.StudentPatch) {
	if check, ok := i.Checks["nisn"]; ok || p.NISN != nil {
		s.PendingNISN = check.Outcome != "confirmed"
	}
	if check, ok := i.Checks["nik"]; ok || p.NIK != nil {
		s.PendingNIK = check.Outcome != "confirmed"
	}
}
