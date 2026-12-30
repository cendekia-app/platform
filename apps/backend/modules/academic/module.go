// Package academic owns what is taught and when: curriculum and phases, subjects, teaching assignments and the
// timetable with rooms and clash checks.
package academic

import (
	"bytes"
	"cmp"
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "academic"

// Module is the academic module. Everything it serves stays behind ReportsFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "attendance", "org", "people", "roster", "audit", "entitlement"}},
	fx.Provide(fx.Private, newService, newFamily, http.NewHandler),
	fx.Provide(fx.Annotate(func(s *application.Service) teaching { return teaching{s} }, fx.As(new(Teaching)), fx.As(new(LessonsTaught)))),
	app.ProvideRoutes(http.Handler.Routes),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Audit audit.Service `optional:"true"`
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, owners sources, clock value.Clock) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: familySchool{school{sources: owners, clock: clock}, in.Audit}}
}

type familySchool struct {
	school
	audit audit.Service
}

func (s familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, s.audit, operation); err != nil {
		return fmt.Errorf("record family read: %w", err)
	}
	return nil
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, owners sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{sources: owners, clock: clock}}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access    access.Service        `optional:"true"`
	Units     org.Service           `optional:"true"`
	Workforce people.Workforce      `optional:"true"`
	People    people.Service        `optional:"true"`
	Terms     roster.Terms          `optional:"true"`
	Roster    roster.Service        `optional:"true"`
	Days      attendance.SchoolDays `optional:"true"`
	Flags     *flag.Store           `optional:"true"`
}

type school struct {
	sources
	clock value.Clock
}

func (s school) Open(ctx context.Context) error {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return domain.ErrOff
	}
	on, err := s.Flags.Enabled(ctx, ReportsFlag, scope.Unit, false)
	if err != nil {
		return fmt.Errorf("read report flag: %w", err)
	}
	if !on {
		return domain.ErrOff
	}
	if s.Units == nil || s.People == nil || s.Terms == nil || s.Roster == nil {
		return domain.ErrUnavailable
	}
	return nil
}

func (s school) Timetable(ctx context.Context) error {
	if err := s.Open(ctx); err != nil {
		return err
	}
	scope, _ := tenancy.From(ctx)
	on, err := s.Flags.Enabled(ctx, TimetableFlag, scope.Unit, false)
	if err != nil {
		return fmt.Errorf("read timetable flag: %w", err)
	}
	if !on {
		return domain.ErrTimetableOff
	}
	if s.Access == nil || s.Days == nil {
		return domain.ErrUnavailable
	}
	return nil
}

func (s school) Today() value.Date { return value.Today(s.clock) }

func (s school) Reader(ctx context.Context) (bool, value.ID, error) {
	staff, err := s.Access.CurrentStaff(ctx)
	if err != nil && !errors.Is(err, access.ErrForbidden) {
		return false, staff, fmt.Errorf("find caller: %w", err)
	}
	f, err := s.Access.Filter(ctx, "academic.journal.read", s.Today())
	if err != nil && !errors.Is(err, access.ErrForbidden) {
		return false, staff, fmt.Errorf("limit journals: %w", err)
	}
	return f.All, staff, nil
}

func (s school) SchoolDays(ctx context.Context, first, last value.Date) ([]value.Date, bool, error) {
	days, known, err := s.Days.SchoolDays(ctx, first, last)
	if err != nil {
		return nil, false, fmt.Errorf("read school days: %w", err)
	}
	return days, known, nil
}

func (s school) Level(ctx context.Context) (string, error) {
	if err := s.Open(ctx); err != nil {
		return "", err
	}
	scope, _ := tenancy.From(ctx)
	unit, err := s.Units.Unit(ctx, scope.Unit)
	if err != nil {
		return "", fmt.Errorf("read unit level: %w", err)
	}
	return unit.Level, nil
}

func (s school) Classes(ctx context.Context, year value.ID) ([]application.Class, error) {
	if err := s.Open(ctx); err != nil {
		return nil, err
	}
	rows, err := s.Terms.YearClasses(ctx, year, value.Today(s.clock))
	if errors.Is(err, roster.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read classes: %w", err)
	}
	out := make([]application.Class, len(rows))
	for i, c := range rows {
		out[i] = application.Class{ID: c.ID, SchoolYear: c.SchoolYearID, Name: c.Name, Grade: c.Grade}
	}
	return out, nil
}

func (s school) Assignable(ctx context.Context, staff value.ID) error {
	err := s.People.StaffAssignable(ctx, staff, value.Today(s.clock))
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrTeaching
	}
	if err != nil {
		return fmt.Errorf("check teacher: %w", err)
	}
	return nil
}

func (s school) Teachers(ctx context.Context, year value.ID, on value.Date) ([]application.Teacher, error) {
	if s.Workforce == nil {
		return nil, domain.ErrUnavailable
	}
	semester, err := s.Roster.CurrentSemester(ctx, on)
	if errors.Is(err, roster.ErrNoCurrentSemester) || (err == nil && semester.SchoolYearID != year) {
		return nil, &domain.FieldError{Field: "day", Message: "Pilih tanggal dalam tahun ajaran ini"}
	}
	if err != nil {
		return nil, fmt.Errorf("check lesson date: %w", err)
	}
	staff, err := s.Workforce.StaffOn(ctx, on)
	if err != nil {
		return nil, fmt.Errorf("list available teachers: %w", err)
	}
	var out []application.Teacher
	for _, t := range staff {
		if slices.Contains(t.Positions, "teacher") {
			out = append(out, application.Teacher{ID: t.ID, Name: t.FullName})
		}
	}
	return out, nil
}

func (s school) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if len(staff) == 0 {
		return map[value.ID]string{}, nil
	}
	names, err := s.People.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name staff: %w", err)
	}
	return names, nil
}

func (s school) Pupils(ctx context.Context, class value.ID) ([]application.Pupil, error) {
	ids, err := s.Roster.StudentsIn(ctx, class, value.Today(s.clock))
	if err != nil {
		return nil, fmt.Errorf("read class pupils: %w", err)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.People.StudentsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("name class pupils: %w", err)
	}
	out := make([]application.Pupil, len(rows))
	for i, r := range rows {
		out[i] = application.Pupil{ID: r.ID, Name: r.FullName}
	}
	slices.SortFunc(out, func(a, b application.Pupil) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), bytes.Compare(a.ID[:], b.ID[:]))
	})
	return out, nil
}
