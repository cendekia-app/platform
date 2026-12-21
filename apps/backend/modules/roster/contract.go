package roster

import (
	"context"
	"errors"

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
type ClassGroupRow struct {
	Row                        int32
	SchoolYearName, GradeLevel string // grade level name or code
	Name                       string
	HomeroomIdentifier         string // NIK, NIP, NUPTK or email; empty when absent
	Capacity                   *int32
	AcknowledgedWarnings       []string
}

// PlacementRow is the placement part of one Siswa row: the student the
// importer created or matched, and the class group named in the file.
type PlacementRow struct {
	Row                  int32
	StudentID            people.StudentID
	ClassGroupName       string
	EffectiveFrom        value.Date // "Tanggal Masuk Rombel"; empty means the semester start
	AcknowledgedWarnings []string
}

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
