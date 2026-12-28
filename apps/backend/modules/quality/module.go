// Package quality owns how a school judges itself, and the plan and cash book of its operational grant (BOSP).
package quality

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "quality"

// Module is the quality module. Everything it serves stays behind LeadershipFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "audit", "entitlement", "org", "people", "roster"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type sources struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Audit audit.Service `optional:"true"`
	Org   org.Service   `optional:"true"`
	Desk  roster.Desk
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in sources) *application.Service {
	if in.Pool == nil || in.Org == nil {
		return nil
	}
	return &application.Service{School: school{in.Desk, in.Org}, Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}}
}

type school struct {
	desk  roster.Desk
	units org.Service
}

func (s school) Caller(ctx context.Context) (application.Person, error) {
	by := application.Person{Today: value.Today(s.desk.Clock)}
	if err := s.desk.Open(ctx, LeadershipFlag); err != nil {
		return by, err
	}
	scope, _ := tenancy.From(ctx)
	by.Unit = scope.Unit
	var err error
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, fmt.Errorf("read account: %w", err)
	}
	unit, err := s.units.Unit(ctx, scope.Unit)
	if err != nil {
		return by, fmt.Errorf("read unit level: %w", err)
	}
	by.Kind = domain.KindOf(unit.Level)
	return by, nil
}
