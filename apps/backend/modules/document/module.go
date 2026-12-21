// Package document owns files and generated documents: uploads to object storage, letterhead, and PDFs such as
// passbooks and closing reports. Roadmap: EP-12.
package document

import (
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "document"

//go:embed migrations/*.sql
var migrations embed.FS

type claimInputs struct {
	fx.In
	Objects EvidenceObjects `optional:"true"`
}

// Module declares upload contracts and binds unit logo operations.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"org", "access"}},
	app.ProvideMigrations(Name, migrations),
	fx.Provide(func(in logoInputs) org.LogoStore { return postgres.Leases{Objects: in.Objects} }),
	fx.Provide(func(in claimInputs) UploadClaimer { return postgres.Claims{Objects: in.Objects} }),
	app.ProvideRoutes(func(pool *pgxpool.Pool, clock value.Clock, in logoInputs) app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Document API", Description: "Temporary uploads for units and the console.",
			Tags: []*huma.Tag{{Name: Name, Description: "Document uploads"}}, Contracts: func(c app.Contracts) {
				http.RegisterContracts(c, in.Access, postgres.Leases{Pool: pool, Clock: clock, Objects: in.Objects})
			}}
	}))

type logoInputs struct {
	Objects LogoObjects `optional:"true"`
	fx.In
	Access access.Service `optional:"true"`
}
