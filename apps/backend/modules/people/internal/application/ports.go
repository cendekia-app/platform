// Package application holds people's use cases, one file per area. A use case
// takes domain values, applies the domain rules and persists through the ports
// declared here, which module.go binds to the adapters and to other modules'
// contracts. It imports no HTTP or database package, so it is unit tested with
// in-memory fakes.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// StudentStore persists the students of the caller's unit.
type StudentStore interface {
	// Get returns one student of the unit, or domain.ErrNotFound.
	Get(ctx context.Context, id value.ID) (domain.Student, error)
	// Search lists the unit's students by name key substring, or by NIS and
	// NISN prefix when q is digits; an empty q lists all, by name (FR-036).
	Search(ctx context.Context, q string, after string, limit int32) (page []domain.Student, next string, err error)
	// Write runs fn in one transaction that holds the unit's student lock, so
	// duplicate checks and NIS numbering see a stable view. fn's error rolls
	// the transaction back.
	Write(ctx context.Context, fn func(StudentWriter) error) error
}

// StudentWriter is the store inside StudentStore.Write.
type StudentWriter interface {
	// Get is StudentStore.Get, read after the lock.
	Get(ctx context.Context, id value.ID) (domain.Student, error)
	// NIKDigest returns the keyed digest of the student's stored NIK, or nil
	// when none is stored, so an edit can tell an unchanged NIK from a new one
	// without reading it back.
	NIKDigest(ctx context.Context, id value.ID) ([]byte, error)
	// DuplicateCandidates returns up to five students of the unit with the
	// same name key and birth date (FR-025).
	DuplicateCandidates(ctx context.Context, nameKey string, birthDate domain.Day) ([]value.ID, error)
	// NextNIS returns the next number of series people.nis when the unit's
	// setting people.nis_auto_number is on; on is false when it is off (FR-026).
	NextNIS(ctx context.Context) (nis string, on bool, err error)
	// Insert stores a new student with its first status entry. It returns
	// domain.ErrDuplicateNISN or domain.ErrDuplicateNIS on a taken number.
	Insert(ctx context.Context, s domain.Student, nik *SealedNIK, first domain.StatusEntry) (entryID value.ID, err error)
	// Update stores the student's fields, status and version if the stored
	// version is still previous; nik replaces the stored NIK when changed.
	Update(ctx context.Context, s domain.Student, previous int32, nik NIKChange) error
	// AppendStatus adds one entry to the student's status history.
	AppendStatus(ctx context.Context, studentID value.ID, e domain.StatusEntry) (entryID value.ID, err error)
	// Audit records one write in the same transaction (FR-058).
	Audit(ctx context.Context, a AuditEntry) error
	// Publish stores an event in the module's outbox in the same transaction.
	Publish(ctx context.Context, e event.Event) error
	// Replay returns the student an earlier request with key created, as that
	// request returned it, not as it stands now. found is false for a new key;
	// domain.ErrIdempotencyKeyReused means the key belongs to a different
	// request.
	Replay(ctx context.Context, key string, request []byte) (created domain.Student, found bool, err error)
	// Remember records that key created s, keeping s as the response to
	// replay. s carries its NIK masked, so the store never holds a plain NIK.
	Remember(ctx context.Context, key string, request []byte, s domain.Student) error
}

// SealedNIK is a NIK as the database keeps it: encrypted under a versioned
// key, with a keyed digest for exact matching and the last four digits for
// the masked display (FR-037).
type SealedNIK struct {
	Ciphertext []byte
	KeyVersion int16
	Digest     []byte
	LastFour   string
}

// NIKChange says what an edit does to the stored NIK.
type NIKChange struct {
	Changed bool
	New     *SealedNIK // nil clears it
}

// NIKSealer encrypts and digests a NIK with keys held outside the database.
type NIKSealer interface {
	Seal(nik string) (SealedNIK, error)
	// Digest is the keyed digest Seal stores, for comparing a NIK with a
	// stored one.
	Digest(nik string) ([]byte, error)
}

// StudentQuota guards the foundation's active-student cap from entitlement
// (FR-027). Admit returns domain.ErrStudentQuotaExceeded when adding would
// exceed it on that day. It runs inside the student write.
type StudentQuota interface {
	Admit(ctx context.Context, adding int32, on domain.Day) error
}

// AuditEntry is one write for the audit log. Changes carry the NIK masked and
// never a PIN or match token (FR-058).
type AuditEntry struct {
	Permission string // for example "people.student.update"
	TargetID   value.ID
	Changes    []domain.Change
}

// Events builds the module's outbox events. The module root implements it
// with the published payload types and fills in the unit and foundation from
// the request's scope, so the use cases never import those types.
type Events interface {
	StudentCreated(ctx context.Context, s domain.Student, admission string, at time.Time) (event.Event, error)
	StudentStatusChanged(ctx context.Context, s domain.Student, e domain.StatusEntry, entryID value.ID, at time.Time) (event.Event, error)
}
