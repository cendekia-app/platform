// Package payroll owns pay: components, per-lesson pay, PPh 21 and BPJS, monthly runs and payslips.
package payroll

import (
	"context"
	"embed"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "payroll"

// Module is the payroll module. Everything it serves stays behind PayRunsFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"academic", "access", "audit", "entitlement", "people", "roster"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool      *pgxpool.Pool          `optional:"true"`
	Audit     audit.Service          `optional:"true"`
	Workforce people.Workforce       `optional:"true"`
	Lessons   academic.LessonsTaught `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, desk roster.Desk) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{desk, in.Workforce, in.Lessons}}
}

type school struct {
	roster.Desk
	workforce people.Workforce
	lessons   academic.LessonsTaught
}

func (s school) Caller(ctx context.Context, permission string) (application.Person, error) {
	if err := s.Open(ctx, PayRunsFlag); err != nil {
		return application.Person{}, err
	}
	scope, ok := tenancy.From(ctx)
	if !ok || s.workforce == nil || s.lessons == nil {
		return application.Person{}, roster.ErrUnavailable
	}
	account, err := value.ParseID(scope.Subject)
	if err != nil {
		return application.Person{}, fmt.Errorf("read account: %w", err)
	}
	by, err := s.Desk.Caller(ctx, permission)
	return application.Person{Caller: by, Account: account, Today: value.Today(s.Clock)}, err
}

func (s school) Colleagues(ctx context.Context, first, last value.Date) ([]application.Colleague, error) {
	out, seen := []application.Colleague{}, map[value.ID]bool{}
	for _, day := range slices.Compact([]value.Date{first, last}) {
		rows, err := s.workforce.StaffOn(ctx, day)
		if err != nil {
			return nil, fmt.Errorf("read staff: %w", err)
		}
		for _, r := range rows {
			if !seen[r.ID] {
				seen[r.ID] = true
				out = append(out, application.Colleague{ID: r.ID, Name: r.FullName, Positions: r.Positions})
			}
		}
	}
	return out, nil
}

func (s school) Lessons(ctx context.Context, first, last value.Date) (map[value.ID]int32, error) {
	out, err := s.lessons.LessonsTaught(ctx, first, last)
	if err != nil {
		return nil, fmt.Errorf("read lessons: %w", err)
	}
	return out, nil
}
