// Package entitlement owns which modules each unit may use: start and end dates, student caps, and read-only after
// a module lapses. It also keeps the feature flag catalogue's values and their history. Roadmap: EP-05.
package entitlement

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "entitlement"

// Module is the entitlement module. Its operations are contract stubs until ST-05.1 and its siblings land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "org"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Entitlement API",
			Description: "Which modules each unit may use under its foundation's agreement, with start and end dates, " +
				"the foundation's student quota and read-only access after a module lapses; and the feature flags " +
				"Cendekia staff switch for each unit, with their history.",
			Tags:      []*huma.Tag{{Name: "entitlement", Description: "Hak pakai modul"}},
			Contracts: http.RegisterContracts,
		}
	}),
)
