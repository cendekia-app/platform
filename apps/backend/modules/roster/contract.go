package roster

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"

	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type (
	SchoolYearID = value.ID
	SemesterID   = value.ID
	GradeLevelID = value.ID
	ClassGroupID = value.ID
)

var (
	ErrNotImplemented    = errors.New("roster: not implemented")
	ErrNotFound          = errors.New("roster: not found")
	ErrNoCurrentSemester = errors.New("roster: no current semester")
	ErrOff               = errors.New("roster: module not switched on for this unit") // Desk
	ErrUnavailable       = errors.New("roster: source unavailable")                   // Desk
)

type SemesterInfo struct {
	ID               SemesterID
	SchoolYearID     SchoolYearID
	SchoolYearName   string // "2026/2027"
	Number           int32  // 1 or 2
	StartsOn, EndsOn value.Date
}

// ClassGroupRow is one row of the import template's Rombel sheet (0008).
type ClassGroupRow = application.ClassGroupRow

// PlacementRow is the placement part of one Siswa row: the student the
// importer created or matched, and the class group named in the file.
type PlacementRow = application.PlacementRow

// Homerooms lists distinct teachers assigned on at least one of the supplied school days.
type Homerooms interface {
	HomeroomsOn(context.Context, []value.Date) ([]value.ID, error)
}

type Service interface {
	ClassGroupOf(ctx context.Context, s people.StudentID, on value.Date) (ClassGroupID, error)
	// ClassGroupsOf is ClassGroupOf for a list, in one query. A student without a class that day is left out.
	ClassGroupsOf(ctx context.Context, students []people.StudentID, on value.Date) (map[people.StudentID]ClassGroupID, error)
	StudentsIn(ctx context.Context, c ClassGroupID, on value.Date) ([]people.StudentID, error)
	HomeroomOf(ctx context.Context, c ClassGroupID, on value.Date) (people.StaffID, error)
	CurrentSemester(ctx context.Context, on value.Date) (SemesterInfo, error)
	ClassGroupsLedBy(ctx context.Context, s people.StaffID, on value.Date) ([]ClassGroupID, error)
	// Import (0008).
	ImportClassGroups(ctx context.Context, tx pgx.Tx, rows []ClassGroupRow) ([]people.RowOutcome, error)
	ImportPlacements(ctx context.Context, tx pgx.Tx, rows []PlacementRow) ([]people.RowOutcome, error)
	PlacementCompleteness(ctx context.Context, s SemesterID) (placed, active int32, err error)
}

// ClassNames supplies a class label for documents in the caller's unit.
type ClassNames interface {
	ClassName(context.Context, ClassGroupID) (string, error)
}

// ReportPlacements returns dated class membership within the current unit.
type ReportPlacements interface {
	ReportSpans(context.Context, value.Date, value.Date) ([]ReportSpan, error)
}

type ReportCalendar interface {
	ReportSemester(ctx context.Context, on value.Date) (semester SemesterInfo, closed bool, err error)
}

type ReportSpan struct {
	Student, Class, Grade value.ID
	Name                  string
	Position              int16
	From, To              value.Date
}

type ImportGrades interface {
	ImportGradeLevels(context.Context) ([]string, error)
}

// DailyClasses returns active year groups. A non-zero staff filter requires a
// homeroom assignment both now and on the selected date.
type DailyClasses interface {
	DailyGroups(context.Context, value.ID, value.ID, value.Date, value.Date) ([]DailyGroup, error)
	LockDailyRoster(context.Context, pgx.Tx) error
}

type DailyGroup struct {
	ID   value.ID
	Name string
}

type (
	FeeYear      = application.FeeYear
	FeeSemester  = application.FeeSemester
	FeePlacement = application.FeePlacement
)

// FeeRoster serves billing inside its own transaction. In a writing scope it holds years and placements until commit, so a bill
// matches the roster it was issued from. A year or student outside the unit is ErrNotFound.
type FeeRoster interface {
	FeeYear(ctx context.Context, tx pgx.Tx, year SchoolYearID) (FeeYear, error)
	// FeePlacements answers FeePlacement for many students at once. A student the year does not know is left out.
	FeePlacements(ctx context.Context, tx pgx.Tx, year SchoolYearID, students []people.StudentID, on value.Date) (map[people.StudentID]FeePlacement, error)
	FeePlacement(ctx context.Context, tx pgx.Tx, year SchoolYearID, student people.StudentID, on value.Date) (FeePlacement, error)
	// FeeCandidates lists students placed at any time that year, by ID; no classes means all of them.
	FeeCandidates(ctx context.Context, tx pgx.Tx, year SchoolYearID, classes []ClassGroupID, limit int32) ([]people.StudentID, error)
}

// RolloverCheck is one warning or blocker an owner reports on a year rollover (0028).
type RolloverCheck = domain.RolloverCheck

// RolloverCohort is who leaves and who stays when the next school year opens.
type RolloverCohort struct {
	Graduates, Continuing []people.StudentID
}

// RolloverChecker reads what the pupils still have open, in roster's transaction. It is registered in the group
// "roster.rollover_checks", changes nothing, and fails when it cannot tell.
type RolloverChecker interface {
	CheckRollover(ctx context.Context, tx pgx.Tx, cohort RolloverCohort) ([]RolloverCheck, error)
}

// IntakeYear is a school year and one of its grade levels as admission needs them (0024).
type IntakeYear struct {
	Name       string
	Ended      bool
	GradeName  string
	FirstGrade bool // the lowest grade level the unit teaches
}

type IntakeYears interface {
	// IntakeYear returns ErrNotFound for a year or grade level outside the unit, or one that is archived.
	IntakeYear(ctx context.Context, year SchoolYearID, grade GradeLevelID, today value.Date) (IntakeYear, error)
}

// TermClass is a class of a school year with its homeroom teacher on the day asked for.
type TermClass struct {
	ID, SchoolYearID value.ID
	Name, Grade      string
	GradePosition    int32
	Homeroom         *value.ID
}

// Terms gives academic, grading and communication the classes of a year and the semester a report covers (0033, 0034).
type Terms interface {
	// Semester returns ErrNotFound for a semester outside the unit.
	Semester(ctx context.Context, id SemesterID) (SemesterInfo, error)
	// YearClasses lists the classes of a year in the unit's order; a year outside the unit is ErrNotFound.
	YearClasses(ctx context.Context, year SchoolYearID, on value.Date) ([]TermClass, error)
	// Class returns ErrNotFound for a class outside the unit, archived, or of a closed school year.
	Class(ctx context.Context, id ClassGroupID, on value.Date) (TermClass, error)
}

// Desk answers what a module that works with classes asks about the person at work and the pupils: who is calling, whether the
// unit uses the module, and names. Its sources are optional, so a module's contract builds without them.
type Desk struct {
	fx.In
	Access access.Service   `optional:"true"`
	People people.Service   `optional:"true"`
	Roster Service          `optional:"true"`
	Terms  Terms            `optional:"true"`
	Spans  ReportPlacements `optional:"true"`
	Audit  audit.Service    `optional:"true"`
	Flags  *flag.Store      `optional:"true"`
	Clock  value.Clock
}

type (
	// Caller is the signed-in person. Staff is zero without a staff record; All means the permission covers the whole unit.
	Caller struct {
		Staff value.ID
		All   bool
		At    time.Time
	}
	// Pupil is what a list of pupils shows.
	Pupil struct {
		ID        value.ID
		Name, NIS string
		Active    bool
	}
	// Term is a semester with the names of the classes of its year.
	Term struct {
		SchoolYear  value.ID
		First, Last value.Date
		Classes     map[value.ID]string
	}
)

// Open returns ErrOff unless the unit has every flag on, and ErrUnavailable in a build that lacks a source.
func (d Desk) Open(ctx context.Context, flags ...string) error {
	scope, ok := tenancy.From(ctx)
	if !ok || d.Flags == nil {
		return ErrOff
	}
	for _, key := range flags {
		on, err := d.Flags.Enabled(ctx, key, scope.Unit, false)
		if err != nil {
			return fmt.Errorf("read flag %s: %w", key, err)
		}
		if !on {
			return ErrOff
		}
	}
	if d.Access == nil || d.People == nil || d.Roster == nil || d.Terms == nil || d.Spans == nil || d.Audit == nil {
		return ErrUnavailable
	}
	return nil
}

// Caller finds who signed in and how far a permission reaches.
func (d Desk) Caller(ctx context.Context, permission string) (Caller, error) {
	by := Caller{At: d.Clock.Now()}
	var err error
	if by.Staff, err = d.Access.CurrentStaff(ctx); err != nil && !errors.Is(err, access.ErrForbidden) {
		return by, fmt.Errorf("find caller: %w", err)
	}
	f, err := d.Access.Filter(ctx, permission, value.Today(d.Clock))
	if err != nil && !errors.Is(err, access.ErrForbidden) {
		return by, fmt.Errorf("limit %s: %w", permission, err)
	}
	by.All = f.All
	return by, nil
}

// Term returns ErrNotFound for a semester outside the unit.
func (d Desk) Term(ctx context.Context, semester SemesterID) (Term, error) {
	info, err := d.Terms.Semester(ctx, semester)
	if err != nil {
		return Term{}, fmt.Errorf("read semester: %w", err)
	}
	classes, err := d.Terms.YearClasses(ctx, info.SchoolYearID, info.EndsOn)
	if err != nil {
		return Term{}, fmt.Errorf("read classes: %w", err)
	}
	out := Term{SchoolYear: info.SchoolYearID, First: info.StartsOn, Last: info.EndsOn, Classes: make(map[value.ID]string, len(classes))}
	for _, c := range classes {
		out.Classes[c.ID] = c.Name
	}
	return out, nil
}

// pupilBatch is how many pupils people answers at once.
const pupilBatch = 500

// PupilsByID leaves out pupils the unit does not know.
func (d Desk) PupilsByID(ctx context.Context, ids []people.StudentID) (map[people.StudentID]Pupil, error) {
	wanted := make(map[value.ID]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}
	out := make(map[value.ID]Pupil, len(wanted))
	for some := range slices.Chunk(slices.Collect(maps.Keys(wanted)), pupilBatch) {
		rows, err := d.People.StudentsByIDs(ctx, some)
		if err != nil {
			return nil, fmt.Errorf("read pupils: %w", err)
		}
		for _, r := range rows {
			out[r.ID] = Pupil{ID: r.ID, Name: r.FullName, NIS: r.NIS, Active: r.Status == "active"}
		}
	}
	return out, nil
}

// ByName orders pupils for a list.
func ByName(a, b Pupil) int {
	return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID.String(), b.ID.String()))
}

// Pupils lists a class on a day by name.
func (d Desk) Pupils(ctx context.Context, class ClassGroupID, on value.Date) ([]Pupil, error) {
	ids, err := d.Roster.StudentsIn(ctx, class, on)
	if err != nil {
		return nil, fmt.Errorf("read class: %w", err)
	}
	found, err := d.PupilsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	return slices.SortedFunc(maps.Values(found), ByName), nil
}

// StaffNames leaves out who has no record in the unit.
func (d Desk) StaffNames(ctx context.Context, staff []people.StaffID) (map[people.StaffID]string, error) {
	if len(staff) == 0 {
		return map[value.ID]string{}, nil
	}
	names, err := d.People.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name staff: %w", err)
	}
	return names, nil
}

// Seen records that the caller read these records.
func (d Desk) Seen(ctx context.Context, operation, target string, ids []value.ID) error {
	if len(ids) == 0 {
		return nil
	}
	err := d.Audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: target, TargetIDs: ids, TargetCount: int32(min(len(ids), math.MaxInt32))})
	if err != nil {
		return fmt.Errorf("record read: %w", err)
	}
	return nil
}

// ClassCounter counts unarchived class groups and their current homeroom assignments.
type ClassCounter interface {
	ClassCounts(context.Context, SchoolYearID, value.Date) (groups, assigned int32, err error)
}

// CalendarSlot is the public schedule to which event permissions apply.
type CalendarSlot struct {
	Title      string
	Start, End value.Date
	Version    int32
}

// ReadCalendarSlot keeps the selected calendar version stable through the caller's transaction.
func ReadCalendarSlot(ctx context.Context, tx pgx.Tx, id value.ID) (CalendarSlot, error) {
	var slot CalendarSlot
	var start, end time.Time
	err := tx.QueryRow(ctx, `SELECT title,starts_on,ends_on,version FROM roster.school_event
 WHERE unit_id=`+db.ReadableUnit+` AND id=$1 AND kind IN ('activity','meeting') AND removed_at IS NULL FOR SHARE`, id).Scan(&slot.Title, &start, &end, &slot.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return slot, ErrNotFound
	}
	if err != nil {
		return slot, fmt.Errorf("read scheduled event: %w", err)
	}
	slot.Start, slot.End = value.DateFromUTC(start), value.DateFromUTC(end)
	return slot, nil
}

// HomeroomDays limits a current teacher's register history to days they led
// that class. Ties match the order used by Assignments and ClassGroup.Homeroom.
func HomeroomDays(ctx context.Context, tx db.TenantTx, staff, class value.ID, first, last value.Date) ([]value.Date, error) {
	return db.List(ctx, tx, "read dated homeroom assignments", `SELECT $3::date + day FROM generate_series(0,$4::date-$3::date) day
 WHERE (SELECT staff_id FROM roster.homeroom_assignment WHERE unit_id=tenancy.current_unit()
 AND class_group_id=$2 AND effective_from<=$3::date+day ORDER BY effective_from DESC,created_at DESC,id LIMIT 1)=$1`,
		[]any{staff, class, first, last}, pgx.RowTo[value.Date])
}
