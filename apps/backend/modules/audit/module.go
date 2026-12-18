// Package audit owns the tamper-evident audit trail: every write with actor, role, unit, time, source and old → new
// values, hash-chained per unit, plus the log of sensitive reads. Roadmap: EP-08.
package audit

import (
	"embed"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "audit"

//go:embed migrations/*.sql
var migrations embed.FS

// Module is the audit module. Its operations are contract stubs until ST-08.1 and ST-08.6 land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "org"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Audit API",
			Description: "The audit trail: every write with who made it, from where and what changed, hash-chained per unit " +
				"so no one can alter or remove an entry unnoticed, plus the log of reads of children's sensitive data.",
			Tags:      []*huma.Tag{{Name: "audit", Description: "Jejak audit"}},
			Contracts: http.RegisterContracts,
		}
	}),
	app.ProvideMigrations(Name, migrations),
)
