// Package hr owns staff employment: terms of employment, contracts and appointment letters, and leave.
package hr

import (
	"context"
	"embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "hr"

// Module is the hr module. Everything it serves stays behind StaffOfficeFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "attendance", "audit", "entitlement", "people", "roster"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Vault     people.Admissions     `optional:"true"`
	Pool      *pgxpool.Pool         `optional:"true"`
	Audit     audit.Service         `optional:"true"`
	Workforce people.Workforce      `optional:"true"`
	Days      attendance.SchoolDays `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, desk roster.Desk) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Vault: in.Vault, Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{desk, in.Workforce, in.Days}}
}

type school struct {
	roster.Desk
	workforce people.Workforce
	days      attendance.SchoolDays
}

func (s school) Caller(ctx context.Context, permission string) (application.Person, error) {
	if err := s.Open(ctx, StaffOfficeFlag); err != nil {
		return application.Person{}, err
	}
	scope, ok := tenancy.From(ctx)
	if !ok || s.workforce == nil || s.days == nil {
		return application.Person{}, roster.ErrUnavailable
	}
	account, err := value.ParseID(scope.Subject)
	if err != nil {
		return application.Person{}, fmt.Errorf("read account: %w", err)
	}
	by, err := s.Desk.Caller(ctx, permission)
	return application.Person{Caller: by, Account: account, Today: value.Today(s.Clock)}, err
}

func (s school) Colleagues(ctx context.Context, on value.Date) ([]application.Colleague, error) {
	rows, err := s.workforce.StaffOn(ctx, on)
	if err != nil {
		return nil, fmt.Errorf("read staff: %w", err)
	}
	out := make([]application.Colleague, len(rows))
	for i, r := range rows {
		out[i] = application.Colleague{ID: r.ID, Name: r.FullName, Positions: r.Positions}
	}
	return out, nil
}

func (s school) OpenDays(ctx context.Context, first, last value.Date) (int32, bool, error) {
	open, known, err := s.days.SchoolDays(ctx, first, last)
	if err != nil {
		return 0, false, fmt.Errorf("read school days: %w", err)
	}
	n := int32(len(open)) //nolint:gosec // half a year at most
	if known {
		return n, true, nil
	}
	n = 0
	for day := first; !day.After(last); day = day.AddDays(1) {
		if day.MidnightUTC().Weekday() != time.Sunday {
			n++
		}
	}
	return n, false, nil
}
