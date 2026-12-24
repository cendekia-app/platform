package roster

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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

type Service interface {
	ClassGroupOf(ctx context.Context, s people.StudentID, on value.Date) (ClassGroupID, error)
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
