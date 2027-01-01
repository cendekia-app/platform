// Package attendance owns daily and per-lesson attendance of students and staff, with the reasons (sick, permitted,
// absent, late) and corrections.
package attendance

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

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
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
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
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "people", "roster", "setting", "audit", "entitlement", "org"}},
	fx.Provide(fx.Private, newGate, newService, newFamily, newFamilyLeave, http.NewHandler),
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
	app.ProvideOutbox(Name),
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
	return &application.Service{Clock: clock, Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, Roster: school.Groups}, School: school, Foundation: school}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	GateCards   people.GateCards        `optional:"true"`
	ClassNames  roster.ClassNames       `optional:"true"`
	Org         org.Service             `optional:"true"`
	Entitlement entitlement.Service     `optional:"true"`
	Access      access.Service          `optional:"true"`
	People      people.Service          `optional:"true"`
	Roster      roster.Service          `optional:"true"`
	Groups      roster.DailyClasses     `optional:"true"`
	Settings    setting.Service         `optional:"true"`
	Flags       *flag.Store             `optional:"true"`
	Audit       audit.Service           `optional:"true"`
	Spans       roster.ReportPlacements `optional:"true"`
	Terms       roster.Terms            `optional:"true"`
	History     roster.ReportCalendar   `optional:"true"`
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

// RecapViewer returns who may read a semester recap: an operator of the unit (0005), or whoever Viewer lets in.
func (s sources) RecapViewer(ctx context.Context) (application.Actor, error) {
	actor, err := s.Viewer(ctx)
	if actor.Principal || err != nil && !errors.Is(err, domain.ErrDenied) && !errors.Is(err, domain.ErrNoStaff) {
		return actor, err
	}
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return application.Actor{}, domain.ErrDenied
	}
	roles, e := s.Access.CurrentRoles(ctx)
	if e != nil && !errors.Is(e, access.ErrForbidden) {
		return application.Actor{}, fmt.Errorf("read roles: %w", e)
	}
	if !slices.Contains(roles, "operator") {
		return actor, err
	}
	id, e := value.ParseID(scope.Subject)
	if e != nil {
		return application.Actor{}, domain.ErrDenied
	}
	return application.Actor{ID: id, Operator: true}, nil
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
	return s.groupsFor(ctx, viewer, sem, on, today)
}

func (s sources) ReportClasses(ctx context.Context, viewer application.Actor, on, today value.Date) ([]application.Group, error) {
	if s.History == nil {
		return nil, domain.ErrUnavailable
	}
	sem, closed, err := s.History.ReportSemester(ctx, on)
	if errors.Is(err, roster.ErrNotFound) {
		return nil, domain.ErrNoSemester
	}
	if err != nil || closed && !viewer.Principal && !viewer.Operator {
		return nil, err
	}
	_, groups, err := s.groupsFor(ctx, viewer, sem, on, today)
	return groups, err
}

func (s sources) groupsFor(ctx context.Context, viewer application.Actor, sem roster.SemesterInfo, on, today value.Date) (value.ID, []application.Group, error) {
	if !viewer.Principal && !viewer.Operator && viewer.Staff == (value.ID{}) {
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

// calendarKeys binds the policies a school calendar is made of to the fields of c.
func calendarKeys(c *domain.Calendar) map[string]any {
	return map[string]any{
		"attendance.calendar_confirmed": &c.Confirmed, "attendance.school_week": &c.Week,
		"attendance.holidays": &c.Holidays, "attendance.correction_school_days": &c.Window,
	}
}

// Calendar returns the school days in force on day; the caller checks that the principal has confirmed them.
func (s sources) Calendar(ctx context.Context, day value.Date) (domain.Calendar, error) {
	var c domain.Calendar
	err := s.Settings.Policies(ctx, day, calendarKeys(&c))
	return c, err
}

// Calendars reads the calendar of a whole period once and returns what Calendar would say on each of its days.
func (s sources) Calendars(ctx context.Context, first, last value.Date) (func(value.Date) (domain.Calendar, error), error) {
	keys := slices.Sorted(maps.Keys(calendarKeys(&domain.Calendar{})))
	history, err := s.Settings.PoliciesBetween(ctx, keys, first, last)
	if err != nil {
		return nil, fmt.Errorf("read the calendar of a period: %w", err)
	}
	return func(day value.Date) (domain.Calendar, error) {
		var c domain.Calendar
		err := history.On(day, calendarKeys(&c))
		return c, err
	}, nil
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

func newGate(in storage, school sources, clock value.Clock) *application.Gate {
	if in.Pool == nil {
		return nil
	}
	return &application.Gate{School: school, Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, Clock: clock}
}

func (s sources) Enabled(ctx context.Context) (bool, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return false, nil
	}
	for _, key := range []string{"attendance.devices", dailyRegister} {
		on, err := s.Flags.Enabled(ctx, key, scope.Unit, false)
		if err != nil || !on {
			return false, err
		}
	}
	return true, nil
}

// Device requests have no user session, so check the unit's agreement here.
func (s sources) DeviceZone(ctx context.Context) (*time.Location, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Org == nil || s.Entitlement == nil {
		return nil, domain.ErrUnavailable
	}
	if err := s.Entitlement.Check(ctx, Name, true); err != nil {
		if errors.Is(err, entitlement.ErrModuleNotActive) || errors.Is(err, entitlement.ErrModuleReadOnly) {
			return nil, domain.ErrGateDenied
		}
		return nil, err
	}
	school, err := s.Org.Unit(ctx, scope.Unit)
	if err != nil {
		return nil, err
	}
	zone, err := time.LoadLocation(school.TimeZone)
	if err != nil {
		return nil, fmt.Errorf("load gate time zone: %w", err)
	}
	return zone, nil
}

func (s sources) Identify(ctx context.Context, code string, on value.Date) (application.Visitor, error) {
	var v application.Visitor
	if s.GateCards == nil || s.Roster == nil || s.People == nil || s.ClassNames == nil {
		return v, domain.ErrUnavailable
	}
	owner, err := s.GateCards.GateCard(ctx, code)
	if errors.Is(err, people.ErrNotFound) || owner.Blocked {
		return v, domain.ErrUnreadable
	}
	if err != nil {
		return v, err
	}
	v.Card, v.Student = owner.Card, owner.Student
	return s.locatePupil(ctx, v, on)
}

func (s sources) locatePupil(ctx context.Context, v application.Visitor, on value.Date) (application.Visitor, error) {
	var err error
	v.Class, err = s.Roster.ClassGroupOf(ctx, v.Student, on)
	if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
		return v, domain.ErrUnreadable
	}
	if err != nil {
		return v, err
	}
	if v.Class == (value.ID{}) {
		return v, domain.ErrUnreadable
	}
	v.ClassName, err = s.ClassNames.ClassName(ctx, v.Class)
	if err != nil {
		return v, err
	}
	pupil, err := s.People.Student(ctx, v.Student)
	if errors.Is(err, people.ErrNotFound) {
		return v, domain.ErrUnreadable
	}
	if err != nil {
		return v, err
	}
	fields := strings.Fields(pupil.FullName)
	if len(fields) == 0 {
		return v, domain.ErrUnreadable
	}
	v.FirstName = fields[0]
	return v, nil
}

func (s sources) Link(ctx context.Context, id value.ID, chip, key string) (bool, error) {
	if s.GateCards == nil {
		return false, domain.ErrUnavailable
	}
	replay, err := s.GateCards.LinkChip(ctx, id, chip, key)
	switch {
	case errors.Is(err, people.ErrChipReused):
		return false, domain.ErrReused
	case errors.Is(err, people.ErrNotFound), errors.Is(err, people.ErrChipTaken):
		return false, domain.ErrGateConflict
	default:
		return replay, err
	}
}

func (s sources) ArrivalRead(ctx context.Context, ids []value.ID) error {
	if s.Audit == nil {
		return domain.ErrUnavailable
	}
	return s.Audit.RecordRead(ctx, audit.Read{Operation: "getAttendanceRegisterPreview", Purpose: "view", TargetType: "people.student", TargetIDs: ids, TargetCount: int32(len(ids))}) //nolint:gosec // one class, at most 200
}

// Placements returns who was in which class on which days.
func (s sources) Placements(ctx context.Context, first, last value.Date) ([]application.Placement, error) {
	if s.Spans == nil {
		return nil, domain.ErrUnavailable
	}
	spans, err := s.Spans.ReportSpans(ctx, first, last)
	if err != nil {
		return nil, fmt.Errorf("read placements: %w", err)
	}
	out := make([]application.Placement, len(spans))
	for i, p := range spans {
		out[i] = application.Placement{Student: p.Student, Class: p.Class, From: p.From, To: p.To}
	}
	return out, nil
}

func term(sem roster.SemesterInfo) application.Term {
	return application.Term{ID: sem.ID, Year: sem.SchoolYearName, Number: sem.Number, First: sem.StartsOn, Last: sem.EndsOn}
}

// SemesterOn is the semester that covers a day.
func (s sources) SemesterOn(ctx context.Context, day value.Date) (application.Term, error) {
	if s.History == nil {
		return application.Term{}, domain.ErrUnavailable
	}
	sem, closed, err := s.History.ReportSemester(ctx, day)
	if errors.Is(err, roster.ErrNotFound) {
		return application.Term{}, domain.ErrNoSemester
	}
	if err != nil {
		return application.Term{}, fmt.Errorf("read semester: %w", err)
	}
	out := term(sem)
	out.Closed = closed
	return out, nil
}

// Semester reads one semester of the unit.
func (s sources) Semester(ctx context.Context, id value.ID) (application.Term, error) {
	if s.Terms == nil {
		return application.Term{}, domain.ErrUnavailable
	}
	sem, err := s.Terms.Semester(ctx, id)
	if errors.Is(err, roster.ErrNotFound) {
		return application.Term{}, domain.ErrNoSemester
	}
	if err != nil {
		return application.Term{}, fmt.Errorf("read semester: %w", err)
	}
	return term(sem), nil
}

// Identities names pupils, with the numbers e-Rapor knows them by.
func (s sources) Identities(ctx context.Context, ids []value.ID) ([]application.Identity, error) {
	out := make([]application.Identity, 0, len(ids))
	for some := range slices.Chunk(ids, 500) {
		rows, err := s.People.StudentsByIDs(ctx, some)
		if err != nil {
			return nil, fmt.Errorf("read pupils: %w", err)
		}
		for _, r := range rows {
			out = append(out, application.Identity{ID: r.ID, Name: r.FullName, NIS: r.NIS, NISN: r.NISN})
		}
	}
	if len(out) != len(ids) {
		return nil, domain.ErrUnavailable
	}
	return out, nil
}

// RecapRead logs who read or downloaded a recap; an unlogged read shows nothing.
func (s sources) RecapRead(ctx context.Context, ids []value.ID, purpose string) error {
	if s.Audit == nil {
		return domain.ErrUnavailable
	}
	for some := range slices.Chunk(ids, 500) {
		if err := s.Audit.RecordRead(ctx, audit.Read{
			Operation: "listAttendanceSemesterRecaps", Purpose: purpose, TargetType: "people.student", TargetIDs: some, TargetCount: int32(len(some)), //nolint:gosec // at most 500
		}); err != nil {
			return fmt.Errorf("record recap read: %w", err)
		}
	}
	return nil
}

// ClassName labels a class.
func (s sources) ClassName(ctx context.Context, id value.ID) (string, error) {
	if s.ClassNames == nil {
		return "", domain.ErrUnavailable
	}
	name, err := s.ClassNames.ClassName(ctx, id)
	if err != nil {
		return "", fmt.Errorf("name class: %w", err)
	}
	return name, nil
}

// StaffNames names who made a request.
func (s sources) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if len(staff) == 0 {
		return map[value.ID]string{}, nil
	}
	names, err := s.People.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name staff: %w", err)
	}
	return names, nil
}

// CallerStaff is the staff record of the signed-in account, zero without one.
func (s sources) CallerStaff(ctx context.Context) (value.ID, error) {
	id, err := s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) {
		return value.ID{}, nil
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("find caller: %w", err)
	}
	return id, nil
}

// EachUnit reads the units of a foundation request one at a time.
func (s sources) EachUnit(ctx context.Context, fn func(context.Context, application.FoundationUnit) error) error {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Org == nil {
		return domain.ErrUnavailable
	}
	rows, err := s.Org.UnitsOfFoundation(ctx, scope.Foundation)
	if err != nil {
		return fmt.Errorf("list units: %w", err)
	}
	names := make(map[value.ID]string, len(rows))
	for _, r := range rows {
		names[r.ID] = r.Name
	}
	if err := tenancy.EachUnit(ctx, func(ctx context.Context, id value.ID) error {
		return fn(ctx, application.FoundationUnit{ID: id, Name: names[id]})
	}); err != nil {
		return fmt.Errorf("read a unit of the foundation: %w", err)
	}
	return nil
}

// Keeps reports whether the unit has attendance, and whether it keeps the daily register.
func (s sources) Keeps(ctx context.Context) (bool, bool, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Entitlement == nil || s.Flags == nil {
		return false, false, domain.ErrUnavailable
	}
	if err := s.Entitlement.Check(ctx, Name, false); err != nil {
		if errors.Is(err, entitlement.ErrModuleNotActive) || errors.Is(err, entitlement.ErrModuleReadOnly) {
			return false, false, nil
		}
		return false, false, fmt.Errorf("check attendance entitlement: %w", err)
	}
	on, err := s.Flags.Enabled(ctx, dailyRegister, scope.Unit, false)
	if err != nil {
		return false, false, fmt.Errorf("read attendance flag: %w", err)
	}
	return true, on, nil
}
