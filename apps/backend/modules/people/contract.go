package people

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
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

// MatchCheckedNISN holds the current identity through the caller's transaction.
func MatchCheckedNISN(ctx context.Context, tx pgx.Tx, student StudentID, expected string) (bool, error) {
	var current string
	err := tx.QueryRow(ctx, `SELECT coalesce(nisn,'') FROM people.student WHERE id=$1 FOR SHARE`, student).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check student identity: %w", err)
	}
	return current != "" && current == expected, nil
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
	NIP       string // empty when absent, like NUPTK
	NUPTK     string
	Positions []string // active in the caller's unit on the date
}

// Purpose says why a PIN is checked: "finance.deduction", "finance.withdrawal".
type Purpose string

// StaffRow is one row of the import template's Pegawai sheet (0008).
type StaffRow = application.StaffRow

// StudentRow is one row of the Siswa sheet without its placement columns,
// which roster imports as a PlacementRow.
type StudentRow = application.StudentRow

// GuardianRow is one row of the Wali sheet: one guardian–student link.
type GuardianRow = application.GuardianRow

// RowIssue never echoes a cell value.
type RowIssue = application.RowIssue

type RowOutcome = application.RowOutcome

// Completeness holds the people counts of the completeness report (0008/FR-027).
type Completeness struct {
	ActiveStudents, StudentsWithNISN                  int32
	StudentsWithGuardian, StudentsWithPrimaryGuardian int32
	Guardians, GuardiansWithContact                   int32 // contact: phone or email
}

// ChildGuardian names one child and one guardian.
type ChildGuardian = application.ChildGuardian

// GuardedChild is a child whose guardian the school verified.
type GuardedChild = application.GuardedChild

type Service interface {
	Student(ctx context.Context, id StudentID) (StudentInfo, error)
	StudentsByIDs(ctx context.Context, ids []StudentID) ([]StudentInfo, error) // at most 500
	Guardian(ctx context.Context, id GuardianID) (GuardianInfo, error)         // active link in the scoped unit required
	// GuardianAuthority returns the currently verified authority version for the scoped child.
	GuardianAuthority(ctx context.Context, student StudentID, guardian GuardianID, on value.Date) (authorityID value.ID, validFrom value.Date, validUntil *value.Date, err error)
	// GuardianAuthorities answers GuardianAuthority for many pairs at once. A pair without authority on the day is left out.
	GuardianAuthorities(ctx context.Context, pairs []ChildGuardian, on value.Date) (map[ChildGuardian]value.ID, error)
	// GuardianAuthoritiesIn checks the links in the caller's transaction and holds them through a write.
	GuardianAuthoritiesIn(ctx context.Context, tx pgx.Tx, pairs []ChildGuardian, on value.Date) (map[ChildGuardian]value.ID, error)
	// ChildrenOf lists the students guardian is linked to in the scoped unit with authority in force on the day.
	ChildrenOf(ctx context.Context, guardian GuardianID, on value.Date) ([]GuardedChild, error)
	GuardiansOf(ctx context.Context, id StudentID) ([]GuardianInfo, error) // active links
	// VerifyGuardianPIN uses purpose "unspecified". Both verify functions commit
	// the attempt even if the caller's transaction rolls back.
	VerifyGuardianPIN(ctx context.Context, id GuardianID, pin string) error
	VerifyGuardianPINFor(ctx context.Context, id GuardianID, pin string, p Purpose) error
	Staff(ctx context.Context, id StaffID, on value.Date) (StaffInfo, error)
	// StaffNames maps staff to their full names, ended assignments included; one outside the scoped unit is left out.
	StaffNames(ctx context.Context, ids []StaffID) (map[StaffID]string, error)
	StaffAssignable(ctx context.Context, id StaffID, on value.Date) error
	ActiveStudentsInFoundation(ctx context.Context, foundation value.ID) (int32, error)
	// Import (0008): inside the importer's transaction, same rules as the operations, one outcome per row.
	ImportStaff(ctx context.Context, tx pgx.Tx, rows []StaffRow) ([]RowOutcome, error)
	ImportStudents(ctx context.Context, tx pgx.Tx, rows []StudentRow) ([]RowOutcome, error)
	ImportGuardians(ctx context.Context, tx pgx.Tx, rows []GuardianRow) ([]RowOutcome, error)
	CompletenessCounts(ctx context.Context) (Completeness, error)
}

// DayRange is a run of days, both ends included.
type DayRange = application.DayRange

// Enrolment counts students without naming them.
type Enrolment interface {
	// StudentDays adds up, for each range, the days on which each student of the scoped unit was active.
	StudentDays(ctx context.Context, ranges []DayRange) ([]int64, error)
}

// Heads counts pupils who study now and staff with a position.
type Heads = application.Heads

// Headcount is how many people belong to the scoped unit, without naming them (0054).
type Headcount interface {
	Headcount(ctx context.Context, on value.Date) (Heads, error)
}

// CardOwner is the student a scanned identity card belongs to. Blocked cards still name their owner, so that a desk can
// say why it refuses the card.
type CardOwner struct {
	Card    value.ID
	Student StudentID
	Version int32
	Blocked bool
}

// Cards reads identity cards (0026). A card says who somebody is and authorises nothing.
type Cards interface {
	// StudentCard answers ErrNotFound for a staff card, an unknown code and a unit without cards.
	StudentCard(ctx context.Context, code string) (CardOwner, error)
}

// Births answers a student's date of birth, apart from StudentInfo so that only who needs it sees it (0038).
type Births interface {
	// BornOn answers ErrNotFound for a student who is absent or in another unit.
	BornOn(ctx context.Context, id StudentID) (value.Date, error)
}

// Identity is a student as an official document names them. Empty fields are not recorded.
type Identity struct {
	ID                          StudentID
	Name, NIS, NISN, BirthPlace string
	BornOn                      value.Date
}

// Identities serves letters and graduation documents (0043).
type Identities interface {
	// Identities answers at most 500 students and leaves out one outside the scoped unit.
	Identities(ctx context.Context, ids []StudentID) ([]Identity, error)
}

// Workforce lists who works in the unit (0044).
type Workforce interface {
	// StaffOn lists the staff with a position in the scoped unit on the day, by name, without contact details.
	StaffOn(ctx context.Context, on value.Date) ([]StaffInfo, error)
}

// Genders answers how students are recorded, for a dormitory that is for boys or for girls (0063).
type Genders interface {
	// Genders answers at most 500 students with male or female and leaves out one outside the scoped unit.
	Genders(ctx context.Context, ids []StudentID) (map[StudentID]string, error)
}

// Leaver is a student as the form of another school of the foundation needs them, with one guardian (0057). An empty
// guardian name means that there is none, and an empty phone that none is recorded.
type Leaver = application.Leaver

// Leavers serves pupils who go on to the next school of the foundation.
type Leavers interface {
	// Leavers answers at most 500 students of the scoped unit, each with the named guardian, or with the primary one when guardian is zero.
	Leavers(ctx context.Context, ids []StudentID, guardian GuardianID) (map[StudentID]Leaver, error)
}

// Graduation is one pupil's graduation decided by the unit's year rollover.
type Graduation = application.Graduation

// RolloverStudent is the little a year rollover needs of a student.
type RolloverStudent = application.RolloverStudent

// Rollover serves roster's year rollover inside its transaction (0028).
type Rollover interface {
	// StudentsForRollover lists the unit's active students, or the named ones whatever their status, by name.
	StudentsForRollover(ctx context.Context, tx pgx.Tx, ids []StudentID) ([]RolloverStudent, error)
	// GraduateStudents records each graduation like the ordinary operation and returns the status entries in order.
	GraduateStudents(ctx context.Context, tx pgx.Tx, in []Graduation) ([]value.ID, error)
}

// EvidenceRegistry registers references to evidence already held by the scoped unit.
// Only trusted intake adapters receive this port. No document contents enter people.
type EvidenceRegistry interface {
	RegisterGuardianEvidence(context.Context, value.ID) error
}

type ImportTeachers interface {
	ImportTeacher(context.Context, pgx.Tx, string) (value.ID, error)
}

// Applicant is a child admission accepted, with the guardian who registered them (0024).
type Applicant = application.Applicant

// AdmissionRefusal is why people made no student of an applicant.
type AdmissionRefusal = application.AdmissionRefusal

// BiodataParts is the catalogue of the long biodata, in the order of a form (0059/FR-001). The caller only reads it.
func BiodataParts() []form.Part { return domain.BiodataParts() }

// Admissions serves the admission module (0024).
type Admissions interface {
	// Admit makes a student with one primary guardian link in tx, under the rules of an ordinary new student. A refusal
	// leaves tx as it was.
	Admit(ctx context.Context, tx pgx.Tx, a Applicant) (StudentID, *AdmissionRefusal, error)
	// SealText encrypts one short text for a record of the scoped unit. purpose and record are bound to it.
	SealText(ctx context.Context, purpose string, record value.ID, plain string) (ciphertext []byte, version int16, err error)
	OpenText(ctx context.Context, purpose string, record value.ID, ciphertext []byte, version int16) (string, error)
}

// GateCards is separate from Cards so payment and service desks cannot look up a chip.
type GateCards interface {
	LinkChip(ctx context.Context, card value.ID, chip, key string) (bool, error)
	GateCard(ctx context.Context, code string) (CardOwner, error)
}

var (
	ErrChipTaken  = errors.New("people: chip or card is already bound")
	ErrChipReused = errors.New("people: submission already used for a different binding")
)

// ReadMealAllergies returns only the separate allergy answer. Meals holds the
// processing permission for these pupils in tx and audits access before disclosure.
func ReadMealAllergies(ctx context.Context, tx pgx.Tx, vault Admissions, ids []value.ID) (map[value.ID]string, error) {
	out := make(map[value.ID]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT b.student_id,b.ciphertext,b.key_version FROM people.student_biodata b
 JOIN people.student s ON s.unit_id=b.unit_id AND s.id=b.student_id
 WHERE b.unit_id=`+db.ReadableUnit+` AND s.status='active' AND b.part='health' AND b.student_id=ANY($1)`, ids)
	if err != nil {
		return nil, fmt.Errorf("find allergy records: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id value.ID
		var encrypted []byte
		var key int16
		if err = rows.Scan(&id, &encrypted, &key); err != nil {
			return nil, fmt.Errorf("read allergy record: %w", err)
		}
		plain, e := vault.OpenText(ctx, "student.biodata.health", id, encrypted, key)
		var part struct {
			Allergy string `json:"allergy"`
		}
		if e != nil || json.Unmarshal([]byte(plain), &part) != nil {
			return nil, errors.New("people: unreadable allergy record")
		}
		out[id] = part.Allergy
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("read allergy records: %w", err)
	}
	return out, nil
}
