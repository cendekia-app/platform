// Package people owns the people a school works with: students with their status history, guardians linked across
// units, and staff with their positions. Roadmap: EP-06.
package people

import (
	"embed"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "people"

//go:embed migrations/*.sql
var migrations embed.FS

// Module exposes the people contracts and migrates the student tables. Operations answer 501 until their stories land:
// the student store is built, but its foundation, audit and numbering ports wait for the org, audit and setting
// contracts, so it is not yet provided.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access", "org"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia People API",
			Description: "Students, guardians and staff of a unit. A person belongs to the foundation, " +
				"and each unit sees only its own students, links and assignments.",
			Tags:             []*huma.Tag{{Name: "people", Description: "Students, guardians and staff"}},
			Contracts:        http.RegisterContracts,
			WriteConventions: true,
		}
	}),
	app.ProvideMigrations(Name, migrations),
)
