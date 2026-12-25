// Package consolidation owns the foundation view: consolidated dashboards and finance across units, levies and
// cross-subsidies.
package consolidation

import (
	"context"
	"fmt"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "consolidation"

// Module is the consolidation module. It reads other modules and stores nothing.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"attendance", "finance", "org", "people"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
	app.ProvideRoutes(http.Handler.Routes),
)

// sources are the modules that own the figures. Without a database they are absent and the operations answer 501.
type sources struct {
	fx.In
	Clock      value.Clock
	Flags      *flag.Store           `optional:"true"`
	Org        org.Service           `optional:"true"`
	People     people.Headcount      `optional:"true"`
	Attendance attendance.LatestDays `optional:"true"`
	Finance    finance.Books         `optional:"true"`
}

func newService(in sources) *application.Service {
	if in.Flags == nil || in.Org == nil || in.People == nil || in.Attendance == nil || in.Finance == nil {
		return nil
	}
	return &application.Service{Clock: in.Clock, Directory: directory{in.Org}, School: school{in}}
}

type directory struct{ org org.Service }

func (d directory) Readable(ctx context.Context) (map[value.ID]application.Unit, error) {
	scope, _ := tenancy.From(ctx)
	rows, err := d.org.UnitsOfFoundation(ctx, scope.Foundation)
	if err != nil {
		return nil, fmt.Errorf("list units: %w", err)
	}
	out := make(map[value.ID]application.Unit, len(rows))
	for _, r := range rows {
		out[r.ID] = application.Unit{ID: r.ID, Name: r.Name, Level: r.Level}
	}
	return out, nil
}

type school struct{ sources }

func (s school) Shown(ctx context.Context, unit value.ID) (bool, error) {
	on, err := s.Flags.Enabled(ctx, FoundationFlag, unit, false)
	if err != nil {
		return false, fmt.Errorf("read flag: %w", err)
	}
	return on, nil
}

func (s school) People(ctx context.Context) (application.People, error) {
	n, err := s.sources.People.Headcount(ctx, value.Today(s.Clock))
	if err != nil {
		return application.People{}, fmt.Errorf("count people: %w", err)
	}
	return application.People{Pupils: n.Students, Staff: n.Staff}, nil
}

func (s school) Attendance(ctx context.Context, today value.Date) (*application.Attendance, error) {
	day, err := s.sources.Attendance.LatestDay(ctx, today.AddDays(-14), today)
	if err != nil || day == nil {
		return nil, err //nolint:wrapcheck // attendance says what it read.
	}
	return &application.Attendance{Day: day.Day, Present: int64(day.Present), Counted: int64(day.Recorded)}, nil
}

func (s school) Posted(ctx context.Context, month, today value.Date) ([]application.Posted, error) {
	rows, err := s.Finance.PostedSums(ctx, month, today)
	if err != nil {
		return nil, fmt.Errorf("read finance: %w", err)
	}
	out := make([]application.Posted, len(rows))
	for i, r := range rows {
		out[i] = application.Posted{Kind: r.Kind, Source: r.Source, Amount: r.Amount, Before: r.Day.Before(month)}
	}
	return out, nil
}

func (s school) UnlockedSince(ctx context.Context, today value.Date) (*value.Date, error) {
	day, err := s.Finance.FirstUnlockedDay(ctx, today.AddDays(-1))
	if err != nil {
		return nil, fmt.Errorf("read finance: %w", err)
	}
	return day, nil
}
