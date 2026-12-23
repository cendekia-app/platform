package attendance

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

type school struct {
	fx.In
	Pool     *pgxpool.Pool
	Clock    value.Clock
	Access   access.Service      `optional:"true"`
	People   people.Service      `optional:"true"`
	Roster   roster.Service      `optional:"true"`
	Groups   roster.DailyClasses `optional:"true"`
	Settings setting.Service     `optional:"true"`
	Audit    audit.Service       `optional:"true"`
	Flags    *flag.Store         `optional:"true"`
}

func service(in school) *a.Service {
	return &a.Service{Clock: in.Clock, Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, Roster: in.Groups}, School: in}
}

func (s school) Viewer(ctx context.Context) (a.Actor, error) {
	var actor a.Actor
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || s.Flags == nil {
		return actor, d.ErrDenied
	}
	on, err := s.Flags.Enabled(ctx, "attendance.daily_register", scope.Unit, false)
	if err != nil {
		return actor, err
	}
	if !on {
		return actor, d.ErrDenied
	}
	if s.Access == nil || s.People == nil || s.Roster == nil || s.Groups == nil || s.Settings == nil {
		return actor, d.ErrUnavailable
	}
	actor.ID, err = value.ParseID(scope.Subject)
	if err != nil {
		return actor, d.ErrDenied
	}
	rows, err := s.Access.MembershipsOf(ctx, actor.ID)
	if err != nil {
		return actor, err
	}
	for _, m := range rows {
		if m.UnitID != scope.Unit || m.ReadOnly {
			continue
		}
		if slices.Contains(m.Roles, "principal") {
			actor.Principal = true
			return actor, nil
		}
		if slices.Contains(m.Roles, "homeroom_teacher") {
			actor.Staff, err = s.Access.CurrentStaff(ctx)
			if err != nil || actor.Staff == (value.ID{}) {
				return a.Actor{}, d.ErrDenied
			}
			return actor, nil
		}
	}
	return actor, d.ErrDenied
}

func (s school) Classes(ctx context.Context, viewer a.Actor, on, today value.Date) (value.ID, []a.Group, error) {
	sem, err := s.Roster.CurrentSemester(ctx, on)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return value.ID{}, nil, d.ErrClosed
	}
	if err != nil {
		return value.ID{}, nil, err
	}
	if !viewer.Principal && viewer.Staff == (value.ID{}) {
		return value.ID{}, nil, d.ErrDenied
	}
	rows, err := s.Groups.DailyGroups(ctx, sem.SchoolYearID, viewer.Staff, on, today)
	if err != nil {
		return value.ID{}, nil, err
	}
	out := make([]a.Group, 0, len(rows))
	for _, row := range rows {
		out = append(out, a.Group{ID: row.ID, Name: row.Name})
	}
	sortGroups(out)
	return sem.ID, out, nil
}

func sortGroups(groups []a.Group) {
	slices.SortFunc(groups, func(a, b a.Group) int { return strings.Compare(a.Name, b.Name) })
}

func (s school) Pupils(ctx context.Context, id value.ID, on value.Date) ([]value.ID, error) {
	return s.Roster.StudentsIn(ctx, id, on)
}

func (s school) Names(ctx context.Context, ids []value.ID) ([]a.Group, error) {
	if len(ids) == 0 {
		return []a.Group{}, nil
	}
	rows, err := s.People.StudentsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(rows) != len(ids) {
		return nil, d.ErrUnavailable
	}
	out := make([]a.Group, 0, len(rows))
	for _, row := range rows {
		out = append(out, a.Group{ID: row.ID, Name: row.FullName})
	}
	sortGroups(out)
	return out, nil
}
func (s school) Calendar(ctx context.Context, day value.Date) (d.Calendar, error) {
	var c d.Calendar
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
	if !c.Confirmed {
		return c, d.ErrUnavailable
	}
	return c, nil
}
