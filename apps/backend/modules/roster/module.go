// Package roster owns how a unit is organised in time: school years, semesters, levels, class groups with homeroom
// teachers, and which student is in which class. Roadmap: EP-06.
package roster

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "roster"

//go:embed migrations/*.sql
var migrations embed.FS

// Module provides dated roster reads and the class group operations.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access", "org", "people"}},
	fx.Provide(
		fx.Private,
		fx.Annotate(postgres.NewSchoolYearStore, fx.As(new(application.SchoolYearStore))),
		application.NewSchoolYears,
		postgres.NewGroupStore,
		newGroups,
		newHTTP,
	),
	fx.Provide(fx.Annotate(newService, fx.As(new(Service)))),
	fx.Invoke(subscribe),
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

type routeInputs struct {
	fx.In
	Groups *application.ClassGroups
	Access access.Service `optional:"true"`
}

func newHTTP(in routeInputs) *http.Groups { return &http.Groups{Use: in.Groups, Access: in.Access} }

type subscriptions struct {
	fx.In
	Bus   event.Bus `optional:"true"`
	Store *postgres.GroupStore
}

func subscribe(in subscriptions) error {
	if in.Bus == nil {
		return nil
	}
	if err := in.Bus.Subscribe(people.StaffAssignmentEnded, "roster.end_homerooms", in.Store.StaffEnded); err != nil {
		return fmt.Errorf("subscribe roster: %w", err)
	}
	return nil
}

type service struct {
	groups *application.ClassGroups
	years  *application.SchoolYears
	store  *postgres.GroupStore
}

func newService(groups *application.ClassGroups, years *application.SchoolYears, store *postgres.GroupStore) *service {
	return &service{groups, years, store}
}

func (s *service) ClassGroupOf(ctx context.Context, student value.ID, on value.Date) (value.ID, error) {
	id, err := s.store.ClassGroupOf(ctx, student, on)
	if errors.Is(err, application.ErrUnavailable) {
		return value.ID{}, fmt.Errorf("class group of student: %w", ErrNotImplemented)
	}
	if errors.Is(err, domain.ErrNotFound) {
		return value.ID{}, ErrNotFound
	}
	return id, err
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

func (s *service) ClassGroupsLedBy(ctx context.Context, staff value.ID, on value.Date) ([]value.ID, error) {
	state, err := s.groups.Store.Read(ctx)
	if err != nil {
		return nil, err
	}
	ids := []value.ID{}
	for _, g := range state.Groups {
		if h, ok := g.Homeroom(on); ok && *h.StaffID == staff && !g.Archived {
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

// ST-06.6 provides the student placement list and completeness checks.
func (*service) StudentsIn(context.Context, value.ID, value.Date) ([]value.ID, error) {
	return nil, fmt.Errorf("students in group: %w", ErrNotImplemented)
}

func (*service) PlacementCompleteness(context.Context, value.ID) (int32, int32, error) {
	return 0, 0, fmt.Errorf("placement completeness: %w", ErrNotImplemented)
}

// Bulk imports belong to spec 0008.
func (*service) ImportClassGroups(context.Context, pgx.Tx, []ClassGroupRow) ([]people.RowOutcome, error) {
	return nil, fmt.Errorf("import class groups: %w", ErrNotImplemented)
}

func (*service) ImportPlacements(context.Context, pgx.Tx, []PlacementRow) ([]people.RowOutcome, error) {
	return nil, fmt.Errorf("import placements: %w", ErrNotImplemented)
}
