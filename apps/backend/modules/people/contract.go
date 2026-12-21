package people

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type (
	StudentID  = value.ID
	GuardianID = value.ID
	StaffID    = value.ID
)

var (
	ErrNotImplemented = errors.New("people: not implemented")
	ErrNotFound       = errors.New("people: not found") // absent or in another unit
	ErrPINNotSet      = errors.New("people: PIN not set")
	ErrPINRateLimited = errors.New("people: too many PIN attempts")
)

// ErrPINIncorrect is a wrong PIN that left the guardian unlocked.
type ErrPINIncorrect struct{ AttemptsLeft int32 }

func (e *ErrPINIncorrect) Error() string {
	return fmt.Sprintf("people: wrong PIN, %d attempts left", e.AttemptsLeft)
}

// ErrPINLocked is a guardian locked after five consecutive failures (FR-049).
type ErrPINLocked struct{ Until time.Time }

func (e *ErrPINLocked) Error() string {
	return "people: PIN locked until " + e.Until.UTC().Format(time.RFC3339)
}

type StudentInfo struct {
	ID                   StudentID
	UnitID, FoundationID value.ID
	FullName, NIS, NISN  string // NIS and NISN empty when absent
	Status               string // active | transferred_out | graduated | withdrawn
	StatusSince          value.Date
}

type GuardianInfo struct {
	PersonID     value.ID // stable across staff and guardian records
	ID           GuardianID
	FullName     string
	Relationship string // father | mother | guardian | other
	IsPrimary    bool
	PINStatus    string // not_set | active | locked
}

type StaffInfo struct {
	PersonID  value.ID
	Email     string // staff notification address
	ID        StaffID
	FullName  string
	Positions []string // active in the caller's unit on the date
}

// Purpose says why a PIN is checked: "finance.deduction", "finance.withdrawal".
type Purpose string

// StaffRow is one row of the import template's Pegawai sheet (0008).
type StaffRow struct {
	Row                  int32
	FullName, Gender     string
	NIK, NIP, NUPTK      string // empty when absent
	Email, Phone         string // empty when absent
	Position             string
	StartsOn             value.Date
	AcknowledgedWarnings []string
}

// StudentRow is one row of the Siswa sheet without its placement columns,
// which roster imports as a PlacementRow.
type StudentRow struct {
	Row                                 int32
	FullName, Gender                    string
	BirthDate                           value.Date
	BirthPlace, NIS, NISN, NIK, Address string // empty when absent
	OriginSchoolName, OriginSchoolNPSN  string // present for a transfer_in admission
	AcknowledgedWarnings                []string
}

// GuardianRow is one row of the Wali sheet: one guardian–student link.
type GuardianRow struct {
	Row                     int32
	StudentNIS, StudentNISN string // one required
	FullName, Relationship  string
	IsPrimary               bool
	NIK, Phone, Email       string // empty when absent
	AcknowledgedWarnings    []string
}

// RowIssue never echoes a cell value.
type RowIssue struct {
	Column   string
	Code     string
	Severity string // error | warning
	Message  string // Indonesian
}

type RowOutcome struct {
	Row      int32
	Action   string    // created | updated | unchanged | rejected
	RecordID *value.ID // nil when rejected
	Issues   []RowIssue
}

// Completeness holds the people counts of the completeness report (0008/FR-027).
type Completeness struct {
	ActiveStudents, StudentsWithNISN                  int32
	StudentsWithGuardian, StudentsWithPrimaryGuardian int32
	Guardians, GuardiansWithContact                   int32 // contact: phone or email
}

type Service interface {
	Student(ctx context.Context, id StudentID) (StudentInfo, error)
	StudentsByIDs(ctx context.Context, ids []StudentID) ([]StudentInfo, error) // at most 500
	Guardian(ctx context.Context, id GuardianID) (GuardianInfo, error)         // active link in the scoped unit required
	// GuardianAuthority returns the currently verified authority version for the scoped child.
	GuardianAuthority(ctx context.Context, student StudentID, guardian GuardianID, on value.Date) (authorityID value.ID, validFrom value.Date, validUntil *value.Date, err error)
	GuardiansOf(ctx context.Context, id StudentID) ([]GuardianInfo, error) // active links
	// VerifyGuardianPIN uses purpose "unspecified". Both verify functions commit
	// the attempt even if the caller's transaction rolls back.
	VerifyGuardianPIN(ctx context.Context, id GuardianID, pin string) error
	VerifyGuardianPINFor(ctx context.Context, id GuardianID, pin string, p Purpose) error
	Staff(ctx context.Context, id StaffID, on value.Date) (StaffInfo, error)
	StaffAssignable(ctx context.Context, id StaffID, on value.Date) error
	ActiveStudentsInFoundation(ctx context.Context, foundation value.ID) (int32, error)
	// Import (0008): inside the importer's transaction, same rules as the operations, one outcome per row.
	ImportStaff(ctx context.Context, tx pgx.Tx, rows []StaffRow) ([]RowOutcome, error)
	ImportStudents(ctx context.Context, tx pgx.Tx, rows []StudentRow) ([]RowOutcome, error)
	ImportGuardians(ctx context.Context, tx pgx.Tx, rows []GuardianRow) ([]RowOutcome, error)
	CompletenessCounts(ctx context.Context) (Completeness, error)
}

// EvidenceRegistry registers references to evidence already held by the scoped unit.
// Only trusted intake adapters receive this port. No document contents enter people.
type EvidenceRegistry interface {
	RegisterGuardianEvidence(context.Context, value.ID) error
}
