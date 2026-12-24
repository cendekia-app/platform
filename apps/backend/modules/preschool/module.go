// Package preschool owns a kindergarten's day: who may collect a child and who did, daily notes to guardians and
// observations of development (spec 0060).
package preschool

import (
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/application"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "preschool"

// dailyCare switches everything in this module on for a unit.
const dailyCare = "preschool.daily_care"

// Module is the preschool module. Everything it serves stays behind dailyCare.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "people", "roster"}},
	fx.Provide(fx.Private, newService, newFamily, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Audit audit.Service `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, owners sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{sources: owners, clock: clock, audit: in.Audit}}
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, owners sources, clock value.Clock) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: familySchool{school{sources: owners, clock: clock, audit: in.Audit}}}
}
