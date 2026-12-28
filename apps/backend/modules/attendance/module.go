// Package attendance owns daily and per-lesson attendance of students and staff, with the reasons (sick, permitted,
// absent, late) and corrections.
package attendance

import (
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
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "attendance"

// dailyRegister switches the daily register on for a unit (0022).
const dailyRegister = "attendance.daily_register"

// leaveNotices lets guardians tell the school that a child is away (0037).
const leaveNotices = "attendance.leave_notices"

// Module is the attendance module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "people", "roster", "setting", "audit", "entitlement"}},
	fx.Provide(fx.Private, newService, newFamily, newFamilyLeave, http.NewHandler),
	fx.Provide(fx.Annotate(func(s *application.Service, in sources) absences { return absences{s, in.Flags} }, fx.As(new(Absences)), fx.As(new(LatestDays)))),
	fx.Provide(fx.Annotate(func(in sources) schoolDays { return schoolDays{in} }, fx.As(new(SchoolDays)))),
	// A changed school day changes who counts as absent, so a second person approves each of these.
	setting.ProvidePolicies(
		setting.KeyDef{Key: "attendance.calendar_confirmed", Module: Name, Money: true, Type: "boolean", Default: false},
		setting.KeyDef{Key: "attendance.school_week", Module: Name, Money: true, Type: "weekdays", MinItems: 1, MaxItems: 7, Default: []int32{1, 2, 3, 4, 5, 6}},
		setting.KeyDef{Key: "attendance.holidays", Module: Name, Money: true, Type: "dates", Default: []value.Date{}, MaxItems: domain.MaxHolidays},
		setting.KeyDef{Key: "attendance.correction_school_days", Module: Name, Money: true, Type: "integer", Default: int32(3), MinInteger: 1, MaxInteger: 10},
	),
	app.ProvideRoutes(http.Handler.Routes),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Audit audit.Service `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, school sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Clock: clock, Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, Roster: school.Groups}, School: school}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access   access.Service      `optional:"true"`
	People   people.Service      `optional:"true"`
	Roster   roster.Service      `optional:"true"`
	Groups   roster.DailyClasses `optional:"true"`
	Settings setting.Service     `optional:"true"`
	Flags    *flag.Store         `optional:"true"`
	Audit    audit.Service       `optional:"true"`
}

// Viewer returns the signed-in person as attendance sees them: the principal, or a homeroom teacher with a staff recordomain.
func (s sources) Viewer(ctx context.Context) (application.Actor, error) {
	var actor application.Actor
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return actor, domain.ErrDenied
	}
	if s.Flags == nil {
		return actor, domain.ErrOff
	}
	on, err := s.Flags.Enabled(ctx, dailyRegister, scope.Unit, false)
	if err != nil {
		return actor, err
	}
	if !on {
		return actor, domain.ErrOff
	}
	if s.Access == nil || s.People == nil || s.Roster == nil || s.Groups == nil || s.Settings == nil {
		return actor, domain.ErrUnavailable
	}
	actor.ID, err = value.ParseID(scope.Subject)
	if err != nil {
		return actor, domain.ErrDenied
	}
	return s.resolveRole(ctx, actor, scope.Unit)
}

func (s sources) resolveRole(ctx context.Context, actor application.Actor, unit value.ID) (application.Actor, error) {
	rows, err := s.Access.MembershipsOf(ctx, actor.ID)
	if err != nil {
		return actor, err
	}
	for _, m := range rows {
		if m.UnitID != unit || m.ReadOnly {
			continue
		}
		if slices.Contains(m.Roles, "principal") {
			actor.Principal = true
			return actor, nil
		}
		if slices.Contains(m.Roles, "homeroom_teacher") {
			actor.Staff, err = s.Access.CurrentStaff(ctx)
			if err != nil {
				return application.Actor{}, err
			}
			if actor.Staff == (value.ID{}) {
				return application.Actor{}, domain.ErrNoStaff
			}
			return actor, nil
		}
	}
	return actor, domain.ErrDenied
}

// Classes lists the classes the viewer may open on a day, with the semester that covers it.
func (s sources) Classes(ctx context.Context, viewer application.Actor, on, today value.Date) (value.ID, []application.Group, error) {
	sem, err := s.Roster.CurrentSemester(ctx, on)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return value.ID{}, nil, domain.ErrNoSemester
	}
	if err != nil {
		return value.ID{}, nil, err
	}
	if !viewer.Principal && viewer.Staff == (value.ID{}) {
		return value.ID{}, nil, domain.ErrDenied
	}
	rows, err := s.Groups.DailyGroups(ctx, sem.SchoolYearID, viewer.Staff, on, today)
	if err != nil {
		return value.ID{}, nil, err
	}
	out := make([]application.Group, 0, len(rows))
	for _, row := range rows {
		out = append(out, application.Group{ID: row.ID, Name: row.Name})
	}
	sortGroups(out)
	return sem.ID, out, nil
}

func sortGroups(groups []application.Group) {
	slices.SortFunc(groups, func(a, b application.Group) int { return strings.Compare(a.Name, b.Name) })
}

// Pupils lists a class's members on a day.
func (s sources) Pupils(ctx context.Context, id value.ID, on value.Date) ([]value.ID, error) {
	return s.Roster.StudentsIn(ctx, id, on)
}

// Names returns the pupils in name order.
func (s sources) Names(ctx context.Context, ids []value.ID) ([]application.Group, error) {
	if len(ids) == 0 {
		return []application.Group{}, nil
	}
	rows, err := s.People.StudentsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(rows) != len(ids) {
		return nil, domain.ErrUnavailable
	}
	out := make([]application.Group, 0, len(rows))
	for _, row := range rows {
		out = append(out, application.Group{ID: row.ID, Name: row.FullName})
	}
	sortGroups(out)
	return out, nil
}

// Calendar returns the school days in force on day; the caller checks that the principal has confirmed them.
func (s sources) Calendar(ctx context.Context, day value.Date) (domain.Calendar, error) {
	var c domain.Calendar
	for _, p := range []struct {
		key string
		dst any
	}{
		{"attendance.calendar_confirmed", &c.Confirmed}, {"attendance.school_week", &c.Week}, {"attendance.holidays", &c.Holidays}, {"attendance.correction_school_days", &c.Window},
	} {
		if err := s.Settings.Policy(ctx, p.key, day, p.dst); err != nil {
			return c, err
		}
	}
	return c, nil
}

// TakesLeave reports whether guardians send leave notices to this unit.
func (s sources) TakesLeave(ctx context.Context) (bool, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return false, nil
	}
	on, err := s.Flags.Enabled(ctx, leaveNotices, scope.Unit, false)
	if err != nil {
		return false, fmt.Errorf("read leave flag: %w", err)
	}
	return on, nil
}

// LeavesRead logs who read the reasons; an unlogged read shows nothing.
func (s sources) LeavesRead(ctx context.Context, students []value.ID) error {
	if s.Audit == nil {
		return domain.ErrUnavailable
	}
	if len(students) == 0 {
		return nil
	}
	if err := s.Audit.RecordRead(ctx, audit.Read{
		Operation: "listLeaveNotices", Purpose: "view", TargetType: "people.student", TargetIDs: students, TargetCount: int32(len(students)), //nolint:gosec // at most 500 notices
	}); err != nil {
		return fmt.Errorf("record leave read: %w", err)
	}
	return nil
}

// newFamilyLeave returns nil without a database, like newService.
func newFamilyLeave(in storage, owners sources, clock value.Clock) *application.FamilyLeave {
	if in.Pool == nil {
		return nil
	}
	return &application.FamilyLeave{School: familySchool{flags: owners.Flags, audit: in.Audit}, Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, Clock: clock}
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, owners sources, clock value.Clock) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{School: familySchool{flags: owners.Flags, audit: in.Audit}, Store: postgres.Store{Pool: in.Pool}, Clock: clock}
}

// familySchool implements application.FamilySchool and application.LeaveSchool.
type familySchool struct {
	flags *flag.Store
	audit audit.Service
}

func (f familySchool) Open(ctx context.Context) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Family() || f.flags == nil {
		return domain.ErrOff
	}
	on, err := f.flags.Enabled(ctx, dailyRegister, scope.Unit, false)
	if err != nil {
		return fmt.Errorf("read register flag: %w", err)
	}
	if !on {
		return domain.ErrOff
	}
	return nil
}

// TakesLeave refuses while the unit keeps no register or takes no notices.
func (f familySchool) TakesLeave(ctx context.Context) error {
	if err := f.Open(ctx); err != nil {
		return err
	}
	on, err := (sources{Flags: f.flags}).TakesLeave(ctx)
	if err == nil && !on {
		err = domain.ErrLeaveOff
	}
	return err
}

func (f familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, f.audit, operation); err != nil {
		return fmt.Errorf("record attendance read: %w", err)
	}
	return nil
}
