// Package consolidation owns the foundation view: its units side by side, and how its office governs them through a profile,
// policies and internal audits.
package consolidation

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "consolidation"

// Module is the consolidation module. The overview reads other modules and stores nothing.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"attendance", "audit", "finance", "org", "people"}},
	fx.Provide(fx.Private, newService, newGovernance, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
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

type governing struct {
	fx.In
	Clock value.Clock
	Pool  *pgxpool.Pool         `optional:"true"`
	Flags *flag.Store           `optional:"true"`
	Audit audit.Service         `optional:"true"`
	Org   org.Service           `optional:"true"`
	Peers org.TransferDirectory `optional:"true"`
}

func newGovernance(in governing) *application.Governance {
	if in.Pool == nil || in.Flags == nil || in.Org == nil {
		return nil
	}
	who := office{in}
	return &application.Governance{Clock: in.Clock, Callers: who, Units: who, Records: postgres.Store{Pool: in.Pool, Audit: in.Audit}}
}

// office tells who calls and which unit of their foundation is the office.
type office struct{ governing }

func (o office) Shares(ctx context.Context, unit value.ID) (bool, error) {
	on, err := o.Flags.Enabled(ctx, GovernanceFlag, unit, false)
	if err != nil {
		return false, fmt.Errorf("read flag: %w", err)
	}
	return on, nil
}

func (o office) Caller(ctx context.Context) (application.Person, error) {
	scope, _ := tenancy.From(ctx)
	me := application.Person{Unit: scope.Unit, Today: value.Today(o.Clock)}
	on, err := o.Shares(ctx, scope.Unit)
	if err != nil {
		return me, err
	}
	if !on {
		return me, domain.ErrOff
	}
	if me.Account, err = value.ParseID(scope.Subject); err != nil {
		return me, fmt.Errorf("read account: %w", err)
	}
	unit, err := o.Org.Unit(ctx, scope.Unit)
	if err != nil {
		return me, fmt.Errorf("read unit: %w", err)
	}
	me.Office = unit.Level == org.OfficeLevel
	return me, nil
}

func (o office) OfFoundation(ctx context.Context) (map[value.ID]application.Unit, error) {
	rows, err := org.UnitsBeside(ctx, o.Org, o.Peers)
	if err != nil {
		return nil, fmt.Errorf("list units of the foundation: %w", err)
	}
	out := make(map[value.ID]application.Unit, len(rows))
	for id, r := range rows {
		out[id] = application.Unit{ID: id, Name: r.Name, Level: r.Level}
	}
	return out, nil
}
