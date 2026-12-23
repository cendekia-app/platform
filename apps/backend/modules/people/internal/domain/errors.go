// Package domain holds people's entities, rules and errors. It is plain Go: no
// HTTP, no SQL and no framework, so every rule here is tested without I/O.
//
// Students, guardians and staff carry personal data. Nothing in this package
// logs, and no error message here ever echoes a name, NISN, NIK or NIS.
package domain

import (
	"errors"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrNotFound means the record is not in this unit.
	ErrNotFound = errors.New("data tidak ditemukan")
	// ErrVersionMismatch means the caller's If-Match version is not the stored one (FR-028).
	ErrVersionMismatch = errors.New("data ini baru saja diubah orang lain, muat ulang untuk melihat perubahan")
	// ErrDuplicateNISN means another student of the unit has this verified NISN (FR-024).
	ErrDuplicateNISN = errors.New("NISN sudah dipakai siswa lain di unit ini")
	// ErrDuplicateNIS means another student of the unit has this school number (FR-024).
	ErrDuplicateNIS = errors.New("NIS sudah dipakai siswa lain di unit ini")
	// ErrStudentReadOnly means the student is not active, so only reinstatement changes it (BR-003).
	ErrStudentReadOnly = errors.New("data siswa ini hanya bisa dilihat")
	// ErrStudentNotActive means the action needs an active student (BR-003).
	ErrStudentNotActive = errors.New("siswa tidak berstatus aktif")
	// ErrStudentQuotaExceeded means the foundation's active-student cap would be exceeded (FR-027).
	ErrStudentQuotaExceeded = errors.New("kuota siswa aktif yayasan sudah penuh")
	// ErrIdempotencyKeyReused means the key was used before for a different request.
	ErrIdempotencyKeyReused = errors.New("kunci idempotensi sudah dipakai untuk permintaan lain")
)

// FieldError is a validation-failed problem on one request field. Message is
// plain Indonesian and never contains the submitted value.
type FieldError struct {
	Location string // for example "body.nisn"
	Message  string
}

func (e *FieldError) Error() string { return e.Location + ": " + e.Message }

// ValidationError collects every field problem of one request, so the caller
// answers with one errors[] entry per field (AC-022).
type ValidationError struct{ Fields []*FieldError }

func (e *ValidationError) Error() string {
	locations := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		locations[i] = f.Location
	}
	return "validasi gagal: " + strings.Join(locations, ", ")
}

// fields gathers field errors while a constructor checks its input.
type fields []*FieldError

func (f *fields) add(err *FieldError) {
	if err != nil {
		*f = append(*f, err)
	}
}

func (f fields) err() error {
	if len(f) == 0 {
		return nil
	}
	return &ValidationError{Fields: f}
}

// MaxDuplicateCandidates is how many candidate IDs a possible-duplicate problem lists (FR-025).
const MaxDuplicateCandidates = 5

// PossibleDuplicateError means another student of the unit has the same
// normalized name and birth date, and the operator has not acknowledged it (FR-025).
type PossibleDuplicateError struct{ CandidateIDs []value.ID }

func (e *PossibleDuplicateError) Error() string {
	return "mungkin sudah ada siswa yang sama, periksa dulu sebelum menyimpan"
}

// NewPossibleDuplicate returns the problem for these candidates, or nil when
// there are none. It keeps at most MaxDuplicateCandidates IDs.
func NewPossibleDuplicate(candidates []value.ID) error {
	if len(candidates) == 0 {
		return nil
	}
	return &PossibleDuplicateError{CandidateIDs: candidates[:min(len(candidates), MaxDuplicateCandidates)]}
}

// StudentQuotaError is ErrStudentQuotaExceeded with the foundation's cap.
type StudentQuotaError struct{ Limit int32 }

func (e *StudentQuotaError) Error() string { return ErrStudentQuotaExceeded.Error() }

func (e *StudentQuotaError) Unwrap() error { return ErrStudentQuotaExceeded }
