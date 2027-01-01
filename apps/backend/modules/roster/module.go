// Package roster owns how a unit is organised in time: school years, semesters, levels, class groups with homeroom
// teachers, and which student is in which class. Roadmap: EP-06.
package roster

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "roster"

//go:embed migrations/*.sql
var migrations embed.FS

// Module provides school calendars, grade levels, class groups and enrolments.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access", "org", "people", "audit", "entitlement", "setting"}},
	fx.Provide(fx.Annotate(http.ExportSources, fx.ResultTags(`group:"export.sources,flatten"`))),
	fx.Provide(
		fx.Private,
		fx.Annotate(postgres.NewSchoolYearStore, fx.ParamTags("", `optional:"true"`), fx.As(new(application.SchoolYearStore))),
		application.NewSchoolYears,
		fx.Annotate(postgres.NewGradeLevelStore, fx.ParamTags("", `optional:"true"`)),
		fx.Annotate(postgres.NewSchoolEventStore, fx.ParamTags("", `optional:"true"`), fx.As(new(application.SchoolEventStore))),
		application.NewSchoolEvents,
		fx.Annotate(postgres.NewGroupStore, fx.ParamTags("", "", `optional:"true"`)),
		newEnrolmentStore,
		newRollovers,
		newGroups,
		newHTTP,
	),
	fx.Provide(fx.Annotate(newService, fx.As(new(Service)), fx.As(new(Homerooms)), fx.As(new(ClassNames)), fx.As(new(ReportPlacements)), fx.As(new(ReportCalendar)), fx.As(new(ImportGrades)), fx.As(new(DailyClasses)), fx.As(new(FeeRoster)), fx.As(new(IntakeYears)), fx.As(new(Terms)), fx.As(new(ClassCounter)))),
	fx.Invoke(subscribe),
	// The calendar shows Hijri dates by the ministry's month starts, or a day beside them (0062).
	setting.ProvidePolicies(setting.KeyDef{Key: "roster.hijri_calendar", Module: Name, Type: "choice", Default: "hidden", Options: []string{"hidden", "official", "earlier", "later"}}),
	app.ProvideOutbox(Name),
	app.ProvideRoutes(func(h *http.Groups) app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Roster API",
			Description: "How a unit is organised in time: school years and semesters, grade levels, " +
				"class groups (rombel) with homeroom teachers, and each student's class placement.",
			Tags:             []*huma.Tag{{Name: "roster", Description: "School years, class groups and enrolments"}},
			Contracts:        h.RegisterContracts,
			WriteConventions: true,
		}
	}),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type groupInputs struct {
	fx.In
	Store  *postgres.GroupStore
	Clock  value.Clock
	People people.Service `optional:"true"`
}

func newGroups(in groupInputs) *application.ClassGroups {
	g := &application.ClassGroups{Store: in.Store, Clock: in.Clock}
	if in.People != nil {
		g.Staff = in.People
	}
	return g
}

type enrolmentInputs struct {
	fx.In
	Store *postgres.GroupStore
	Audit audit.Service `optional:"true"`
}

func newEnrolmentStore(in enrolmentInputs) *postgres.EnrolmentStore {
	return &postgres.EnrolmentStore{GroupStore: in.Store, Audit: in.Audit}
}

type rolloverInputs struct {
	fx.In
	Store  *postgres.EnrolmentStore
	Clock  value.Clock
	People people.Service    `optional:"true"`
	Pupils people.Rollover   `optional:"true"`
	Owners []RolloverChecker `group:"roster.rollover_checks"`
}

func newRollovers(in rolloverInputs) *application.Rollovers {
	store := &postgres.RolloverStore{EnrolmentStore: in.Store, People: in.Pupils}
	// Without an owner nobody can say whether a graduate still has money here, so the plan cannot be judged (FR-009).
	if len(in.Owners) > 0 {
		store.Checks = func(ctx context.Context, tx pgx.Tx, graduates, staying []value.ID) ([]domain.RolloverCheck, error) {
			var out []domain.RolloverCheck
			for _, owner := range in.Owners {
				found, err := owner.CheckRollover(ctx, tx, RolloverCohort{Graduates: graduates, Continuing: staying})
				if err != nil {
					return nil, fmt.Errorf("check rollover: %w", err)
				}
				out = append(out, found...)
			}
			return out, nil
		}
	}
	u := &application.Rollovers{Store: store, Clock: in.Clock}
	if in.People != nil {
		u.Staff = in.People
	}
	return u
}

type unitLevel struct{ directory org.Service }

func (u unitLevel) Level(ctx context.Context) (string, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || u.directory == nil {
		return "", application.ErrUnavailable
	}
	unit, err := u.directory.Unit(ctx, scope.Unit)
	if err != nil {
		return "", fmt.Errorf("read unit level: %w", err)
	}
	return unit.Level, nil
}

type routeInputs struct {
	Years      *application.SchoolYears
	Events     *application.SchoolEvents
	Grades     *postgres.GradeLevelStore
	Directory  org.Service `optional:"true"`
	Enrolments *postgres.EnrolmentStore
	People     people.Service      `optional:"true"`
	Core       entitlement.Service `optional:"true"`
	fx.In
	Groups    *application.ClassGroups
	Rollovers *application.Rollovers
	Flags     *flag.Store    `optional:"true"`
	Access    access.Service `optional:"true"`
}

func newHTTP(in routeInputs) *http.Groups {
	return &http.Groups{
		Years:      in.Years,
		Events:     in.Events,
		Grades:     application.NewGradeLevels(in.Grades, unitLevel{in.Directory}),
		Use:        in.Groups,
		Access:     in.Access,
		Core:       in.Core,
		Rollovers:  in.Rollovers,
		Flags:      in.Flags,
		Enrolments: application.Enrolments{Store: in.Enrolments, People: in.People},
	}
}

type subscriptions struct {
	Enrolments *postgres.EnrolmentStore
	fx.In
	Bus   event.Bus `optional:"true"`
	Store *postgres.GroupStore
}

func subscribe(in subscriptions) error {
	if in.Bus != nil {
		if err := in.Bus.Subscribe(people.StaffAssignmentEnded, "roster.end_homerooms", in.Store.StaffEnded); err != nil {
			return fmt.Errorf("subscribe roster homerooms: %w", err)
		}
		if err := in.Bus.Subscribe(people.StudentTransferred, "roster.end_transferred_enrolments", in.Enrolments.Transferred); err != nil {
			return fmt.Errorf("subscribe roster transfers: %w", err)
		}
		if err := in.Bus.Subscribe(people.StudentStatusChanged, "roster.end_enrolments", in.Enrolments.StatusChanged); err != nil {
			return fmt.Errorf("subscribe roster status: %w", err)
		}
	}
	return nil
}

type service struct {
	people  people.Service
	imports *postgres.EnrolmentStore
	grades  *postgres.GradeLevelStore
	groups  *application.ClassGroups
	years   *application.SchoolYears
	store   *postgres.GroupStore
}

func newService(in groupInputs, groups *application.ClassGroups, years *application.SchoolYears, store *postgres.GroupStore, imports *postgres.EnrolmentStore, grades *postgres.GradeLevelStore) *service {
	return &service{in.People, imports, grades, groups, years, store}
}

func (s *service) ClassGroupOf(ctx context.Context, student value.ID, on value.Date) (value.ID, error) {
	id, err := s.store.ClassGroupOf(ctx, student, on)
	if errors.Is(err, domain.ErrNotFound) {
		return value.ID{}, ErrNotFound
	}
	return id, err
}

func (s *service) ClassGroupsOf(ctx context.Context, students []value.ID, on value.Date) (map[value.ID]value.ID, error) {
	return s.store.ClassGroupsOf(ctx, students, on)
}

func (s *service) HomeroomOf(ctx context.Context, id value.ID, on value.Date) (value.ID, error) {
	g, err := s.groups.Get(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return value.ID{}, ErrNotFound
	}
	if err != nil {
		return value.ID{}, err
	}
	h, ok := g.Homeroom(on)
	if !ok {
		return value.ID{}, ErrNotFound
	}
	return *h.StaffID, nil
}

func (s *service) HomeroomsOn(ctx context.Context, days []value.Date) ([]value.ID, error) {
	state, err := s.groups.Store.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("read homeroom history: %w", err)
	}
	seen := make(map[value.ID]bool)
	var ids []value.ID
	for _, g := range state.Groups {
		for _, day := range days {
			h, ok := g.Homeroom(day)
			if ok && !g.Archived && !state.Over(g, day) && !seen[*h.StaffID] {
				seen[*h.StaffID] = true
				ids = append(ids, *h.StaffID)
			}
		}
	}
	return ids, nil
}

func (s *service) ClassGroupsLedBy(ctx context.Context, staff value.ID, on value.Date) ([]value.ID, error) {
	state, err := s.groups.Store.Read(ctx)
	if err != nil {
		return nil, err
	}
	ids := []value.ID{}
	for _, g := range state.Groups {
		if h, ok := g.Homeroom(on); ok && *h.StaffID == staff && !g.Archived && !state.Over(g, on) {
			ids = append(ids, g.ID)
		}
	}
	return ids, nil
}

func (s *service) CurrentSemester(ctx context.Context, on value.Date) (SemesterInfo, error) {
	y, sem, err := s.years.CurrentSemester(ctx, &on)
	if errors.Is(err, domain.ErrNoCurrentSemester) {
		return SemesterInfo{}, ErrNoCurrentSemester
	}
	if err != nil {
		return SemesterInfo{}, err
	}
	return SemesterInfo{ID: sem.ID, SchoolYearID: y.ID, SchoolYearName: y.Name, Number: sem.Number, StartsOn: sem.Period.Start, EndsOn: sem.Period.End}, nil
}

func (s *service) StudentsIn(ctx context.Context, group value.ID, on value.Date) ([]value.ID, error) {
	return s.store.StudentsIn(ctx, group, on)
}

func (s *service) PlacementCompleteness(ctx context.Context, semester value.ID) (int32, int32, error) {
	if s.people == nil {
		return 0, 0, application.ErrUnavailable
	}
	counts, err := s.people.CompletenessCounts(ctx)
	if err != nil {
		return 0, 0, err
	}
	on := value.Today(s.groups.Clock)
	ids, err := s.imports.PlacedStudents(ctx, semester, on)
	if err != nil {
		return 0, 0, err
	}
	var placed int32
	for batch := range slices.Chunk(ids, 500) {
		students, e := s.people.StudentsByIDs(ctx, batch)
		if e != nil {
			return 0, 0, e
		}
		for _, student := range students {
			if student.Status == "active" {
				placed++
			}
		}
	}
	return placed, counts.ActiveStudents, nil
}

func (s *service) ClassCounts(ctx context.Context, year value.ID, on value.Date) (int32, int32, error) {
	state, err := s.store.Read(ctx)
	if err != nil {
		return 0, 0, err
	}
	var groups, assigned int32
	for _, g := range state.Groups {
		if g.Archived || g.SchoolYearID != year {
			continue
		}
		groups++
		if _, ok := g.Homeroom(on); ok {
			assigned++
		}
	}
	return groups, assigned, nil
}

// Bulk imports belong to spec 0008.
func (s *service) ImportClassGroups(ctx context.Context, tx pgx.Tx, rows []ClassGroupRow) ([]people.RowOutcome, error) {
	return s.imports.ImportClassGroups(ctx, tx, rows)
}

func (s *service) ImportPlacements(ctx context.Context, tx pgx.Tx, rows []PlacementRow) ([]people.RowOutcome, error) {
	return s.imports.ImportPlacements(ctx, tx, rows)
}

func (s *service) ClassName(ctx context.Context, id value.ID) (string, error) {
	g, err := s.groups.Get(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return "", ErrNotFound
	}
	return g.Name, err
}

func (s *service) ReportSpans(ctx context.Context, from, to value.Date) ([]ReportSpan, error) {
	var spans []ReportSpan
	err := s.store.VisitSpans(ctx, from, to, func(student, class, grade value.ID, name string, position int16, start, end value.Date) {
		spans = append(spans, ReportSpan{Student: student, Class: class, Grade: grade, Name: name, Position: position, From: start, To: end})
	})
	return spans, err
}

func (s *service) ImportGradeLevels(ctx context.Context) ([]string, error) {
	levels, err := s.grades.GradeLevels(ctx, false)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(levels))
	for i, g := range levels {
		names[i] = g.Name
	}
	return names, nil
}

func (s *service) IntakeYear(ctx context.Context, year SchoolYearID, grade GradeLevelID, today value.Date) (IntakeYear, error) {
	y, err := s.years.Get(ctx, year)
	if err != nil {
		return IntakeYear{}, feeRosterError(err)
	}
	grades, err := s.grades.GradeLevels(ctx, false)
	if err != nil {
		return IntakeYear{}, err
	}
	i := slices.IndexFunc(grades, func(g domain.GradeLevel) bool { return g.ID == grade })
	if i < 0 {
		return IntakeYear{}, ErrNotFound
	}
	first := !slices.ContainsFunc(grades, func(g domain.GradeLevel) bool { return g.Position < grades[i].Position })
	return IntakeYear{Name: y.Name, Ended: y.Status == domain.Closed || y.Period.End.Before(today), GradeName: grades[i].Name, FirstGrade: first}, nil
}

func (s *service) FeeYear(ctx context.Context, tx pgx.Tx, year SchoolYearID) (FeeYear, error) {
	out, err := postgres.FeeYear(ctx, tx, year)
	return out, feeRosterError(err)
}

func (s *service) FeePlacement(ctx context.Context, tx pgx.Tx, year SchoolYearID, student people.StudentID, on value.Date) (FeePlacement, error) {
	out, err := postgres.FeePlacement(ctx, tx, year, student, on)
	return out, feeRosterError(err)
}

func (s *service) FeePlacements(ctx context.Context, tx pgx.Tx, year SchoolYearID, students []people.StudentID, on value.Date) (map[people.StudentID]FeePlacement, error) {
	return postgres.FeePlacements(ctx, tx, year, students, on)
}

func (s *service) FeeCandidates(ctx context.Context, tx pgx.Tx, year SchoolYearID, classes []ClassGroupID, limit int32) ([]people.StudentID, error) {
	return postgres.FeeCandidates(ctx, tx, year, classes, limit)
}

func feeRosterError(err error) error {
	if errors.Is(err, domain.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func (s *service) LockDailyRoster(ctx context.Context, tx pgx.Tx) error {
	return postgres.LockDailyRoster(ctx, tx)
}

func (s *service) DailyGroups(ctx context.Context, year, staff value.ID, day, today value.Date) ([]DailyGroup, error) {
	state, err := s.groups.Store.Read(ctx)
	if err != nil {
		return nil, err
	}
	out := []DailyGroup{}
	for _, g := range state.Groups {
		if g.Archived || g.SchoolYearID != year {
			continue
		}
		if staff != (value.ID{}) {
			past, ok := g.Homeroom(day)
			current, active := g.Homeroom(today)
			if !ok || !active || *past.StaffID != staff || *current.StaffID != staff {
				continue
			}
		}
		out = append(out, DailyGroup{g.ID, g.Name})
	}
	return out, nil
}

func (s *service) Semester(ctx context.Context, id SemesterID) (SemesterInfo, error) {
	return s.findSemester(ctx, func(_ domain.SchoolYear, sem domain.Semester) bool { return sem.ID == id })
}

func (s *service) ReportSemester(ctx context.Context, on value.Date) (SemesterInfo, bool, error) {
	var closed bool
	info, err := s.findSemester(ctx, func(y domain.SchoolYear, sem domain.Semester) bool {
		closed = y.Status == domain.Closed
		return (closed || y.Status == domain.Active) && sem.Period.Contains(on)
	})
	return info, closed && err == nil, err
}

func (s *service) findSemester(ctx context.Context, match func(domain.SchoolYear, domain.Semester) bool) (SemesterInfo, error) {
	years, err := s.years.List(ctx)
	if err != nil {
		return SemesterInfo{}, err
	}
	for _, y := range years {
		for _, sem := range y.Semesters {
			if match(y, sem) {
				return SemesterInfo{ID: sem.ID, SchoolYearID: y.ID, SchoolYearName: y.Name, Number: sem.Number, StartsOn: sem.Period.Start, EndsOn: sem.Period.End}, nil
			}
		}
	}
	return SemesterInfo{}, ErrNotFound
}

func (s *service) YearClasses(ctx context.Context, year SchoolYearID, on value.Date) ([]TermClass, error) {
	if _, err := s.years.Get(ctx, year); err != nil {
		return nil, feeRosterError(err)
	}
	grades, err := s.grades.GradeLevels(ctx, true)
	if err != nil {
		return nil, err
	}
	levels := make(map[value.ID]domain.GradeLevel, len(grades))
	for _, g := range grades {
		levels[g.ID] = g
	}
	state, err := s.groups.Store.Read(ctx)
	if err != nil {
		return nil, err
	}
	out := []TermClass{}
	for _, g := range state.Groups {
		if g.SchoolYearID != year || g.Archived {
			continue
		}
		c := TermClass{ID: g.ID, SchoolYearID: year, Name: g.Name, Grade: levels[g.GradeLevelID].Name, GradePosition: levels[g.GradeLevelID].Position}
		if h, ok := g.Homeroom(on); ok {
			c.Homeroom = h.StaffID
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b TermClass) int {
		return cmp.Or(cmp.Compare(a.GradePosition, b.GradePosition), strings.Compare(a.Name, b.Name))
	})
	return out, nil
}

func (s *service) Class(ctx context.Context, id ClassGroupID, on value.Date) (TermClass, error) {
	state, err := s.groups.Store.Read(ctx)
	if err != nil {
		return TermClass{}, err
	}
	for _, g := range state.Groups {
		if g.ID != id || g.Archived {
			continue
		}
		year, err := s.years.Get(ctx, g.SchoolYearID)
		if err != nil {
			return TermClass{}, feeRosterError(err)
		}
		if year.Status == domain.Closed {
			break
		}
		classes, err := s.YearClasses(ctx, g.SchoolYearID, on)
		if err != nil {
			return TermClass{}, err
		}
		if i := slices.IndexFunc(classes, func(c TermClass) bool { return c.ID == id }); i >= 0 {
			return classes[i], nil
		}
	}
	return TermClass{}, ErrNotFound
}
