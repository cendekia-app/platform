// Package search brings together records and work a person may open.
package search

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/search/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/search/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/search/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/search/internal/domain"
)

const Name = "search"

//go:embed migrations/*.sql
var migrations embed.FS

var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "administration", "affairs", "attendance", "boarding", "finance", "grading", "audit", "entitlement", "org", "people", "roster"}},
	app.ProvideMigrations(Name, migrations),
	fx.Provide(fx.Private, newService),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	fx.Invoke(subscribe),
	app.ProvideRoutes(http.Routes),
)

type sources struct {
	fx.In
	Pool        *pgxpool.Pool       `optional:"true"`
	Org         org.Service         `optional:"true"`
	Entitlement entitlement.Service `optional:"true"`
	Bus         event.Bus           `optional:"true"`
}

type school struct {
	roster.Desk
	sources
}

func newService(desk roster.Desk, in sources) *a.Service {
	if in.Pool == nil {
		return nil
	}
	return &a.Service{School: school{desk, in}, Store: postgres.Store{Pool: in.Pool, Audit: desk.Audit}, Clock: desk.Clock}
}

func (s school) today(ctx context.Context) (value.Date, string, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Org == nil {
		return value.Date{}, "", d.ErrDenied
	}
	unit, err := s.Org.Unit(ctx, scope.Unit)
	if err != nil {
		return value.Date{}, "", err
	}
	loc, err := time.LoadLocation(unit.TimeZone)
	if err != nil {
		return value.Date{}, "", fmt.Errorf("load time zone: %w", err)
	}
	today, err := value.ParseDate(s.Clock.Now().In(loc).Format(time.DateOnly))
	return today, unit.TimeZone, err
}

func (s school) automation(ctx context.Context, write bool) error {
	if err := s.Open(ctx, "search.automation", "attendance.daily_register"); err != nil {
		return err
	}
	if s.Entitlement == nil {
		return d.ErrDenied
	}
	return s.Entitlement.Check(ctx, "attendance", write)
}

func (s school) staffRoles(ctx context.Context) (value.ID, []string, error) {
	var none value.ID
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || s.Access == nil || scope.Family() {
		return none, nil, d.ErrDenied
	}
	staff, err := s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) || err == nil && staff == (value.ID{}) {
		return none, nil, a.ErrStaff
	}
	if err != nil {
		return none, nil, err
	}

	account, err := value.ParseID(scope.Subject)
	if err != nil {
		return none, nil, d.ErrDenied
	}
	memberships, err := s.Access.MembershipsOf(ctx, account)
	if err != nil {
		return none, nil, err
	}
	var roles []string
	for _, m := range memberships {
		if m.UnitID == scope.Unit && !m.ReadOnly {
			roles = m.Roles
			break
		}
	}
	return staff, roles, nil
}

func (s school) open(ctx context.Context, permission string, by a.Viewer, write bool) error {
	switch permission {
	case a.ReadTimeline:
		return s.Open(ctx, "search.timeline")
	case a.ManageRules:
		if !by.Principal {
			return d.ErrDenied
		}
	case a.ManageTasks:
		if !by.Homeroom {
			return d.ErrDenied
		}
	default:
		return d.ErrDenied
	}
	return s.automation(ctx, write)
}

func (s school) Viewer(ctx context.Context, permission string, write bool) (a.Viewer, error) {
	staff, roles, err := s.staffRoles(ctx)
	if err != nil {
		return a.Viewer{}, err
	}
	by := a.Viewer{Staff: staff, Principal: slices.Contains(roles, "principal"), Homeroom: slices.Contains(roles, "homeroom_teacher")}
	if err = s.open(ctx, permission, by, write); err != nil {
		return by, err
	}
	by.Today, by.Zone, err = s.today(ctx)
	if err != nil {
		return by, err
	}
	if permission == a.ReadTimeline && slices.Contains(roles, "teacher") {
		info, e := s.People.Staff(ctx, by.Staff, by.Today)
		if e != nil && !errors.Is(e, people.ErrNotFound) {
			return by, e
		}
		by.Counsellor = slices.Contains(info.Positions, "counselor")
	}
	if !by.Principal && !by.Counsellor && !by.Homeroom {
		return by, d.ErrDenied
	}
	if by.Homeroom {
		by.Classes, err = s.Roster.ClassGroupsLedBy(ctx, by.Staff, by.Today)
	}
	return by, err
}

func (s school) Names(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	pupils, err := s.PupilsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[value.ID]string{}
	for id, p := range pupils {
		out[id] = p.Name
	}
	return out, nil
}

func (s school) Enrolled(ctx context.Context, class value.ID, on value.Date) ([]value.ID, error) {
	return s.Roster.StudentsIn(ctx, class, on)
}

func (s school) Seen(ctx context.Context, op string, ids []value.ID) error {
	return s.Desk.Seen(ctx, op, "people.student", ids)
}

func subscribe(desk roster.Desk, in sources) error {
	if in.Bus == nil || in.Pool == nil {
		return nil
	}
	s := school{desk, in}
	store := postgres.Store{Pool: in.Pool}
	return in.Bus.Subscribe(attendance.RegisterSaved, "search.weekly_attendance", func(ctx context.Context, e event.Event) error {
		scope, ok := tenancy.From(ctx)
		var saved attendance.RegisterSavedV1
		if !ok || !scope.Write || e.UnitID != scope.Unit || json.Unmarshal(e.Payload, &saved) != nil || saved.Version != 1 || saved.Class == (value.ID{}) || saved.Day.IsZero() {
			return event.Poison(errors.New("invalid register event"))
		}
		var today value.Date
		err := s.automation(ctx, true)
		switch {
		case errors.Is(err, roster.ErrOff), errors.Is(err, entitlement.ErrModuleNotActive), errors.Is(err, entitlement.ErrModuleReadOnly):
		case err != nil:
			return err
		default:
			today, _, err = s.today(ctx)
			if err != nil {
				return err
			}
			if saved.Day.After(today) || saved.Day.Before(d.Monday(today)) {
				today = value.Date{}
			}
		}
		return store.Consume(ctx, e, saved.Class, today)
	})
}

func (s school) Classes(ctx context.Context, on value.Date) ([]a.Choice, error) {
	term, err := s.Roster.CurrentSemester(ctx, on)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return []a.Choice{}, nil
	}
	if err != nil {
		return nil, err
	}
	classes, err := s.Terms.YearClasses(ctx, term.SchoolYearID, on)
	if err != nil {
		return nil, err
	}
	out := make([]a.Choice, len(classes))
	for i, c := range classes {
		out[i] = a.Choice{ID: c.ID, Name: c.Name}
	}
	return out, nil
}

func (s school) ClassOf(ctx context.Context, id value.ID, on value.Date) (value.ID, error) {
	class, err := s.Roster.ClassGroupOf(ctx, id, on)
	if errors.Is(err, roster.ErrNotFound) {
		return value.ID{}, d.ErrMissing
	}
	return class, err
}

type source struct {
	key, module, permission string
	flags                   []string
}

// Sources only grants the named projections, never an entire module.
func (s school) Sources(ctx context.Context, h a.History) (map[string]bool, error) {
	allowed := map[string]bool{}
	for _, src := range []source{
		{"attendance", "attendance", "attendance.register.read", []string{"attendance.daily_register"}},
		{"score", "grading", "grading.report_card.read", []string{"grading.report_cards"}},
		{"due", "finance", "finance.fee_invoice.read", []string{"finance.fees"}},
		{"award", "affairs", "affairs.achievement.read", []string{"affairs.student_life"}},
		{"incident", "affairs", "affairs.incident.read", []string{"affairs.student_life"}},
		{"visit", "boarding", "boarding.health_record.read", []string{"boarding.residence", "boarding.health_post"}},
		{"letter", "administration", "administration.letter.read", []string{"administration.office"}},
	} {
		if src.key == "attendance" && !h.Principal && !slices.Contains(h.Classes, h.Class) {
			continue
		}
		err := s.Access.Can(ctx, src.permission, access.Target{ClassGroupID: &h.Class, On: h.Today})
		if errors.Is(err, access.ErrForbidden) || errors.Is(err, access.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err = s.Open(ctx, src.flags...); errors.Is(err, roster.ErrOff) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if s.Entitlement == nil {
			return nil, roster.ErrUnavailable
		}
		if err = s.Entitlement.Check(ctx, src.module, false); errors.Is(err, entitlement.ErrModuleNotActive) {
			continue
		}
		if err != nil {
			return nil, err
		}
		allowed[src.key] = true
	}
	return allowed, nil
}
