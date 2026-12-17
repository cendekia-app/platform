// Package privacy owns UU PDP duties: privacy notices per foundation, consent per purpose, and data subject
// requests with their deadlines. Roadmap: EP-08.
package privacy

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "privacy"

// Module is the privacy module. Its operations are contract stubs until ST-08.3 and its siblings land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "org", "people", "document"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Privacy API",
			Description: "UU PDP duties for each foundation: privacy notices, guardian consent per purpose, data subject " +
				"requests tracked against their due time, and personal data breach incidents with their notices.",
			Tags:      []*huma.Tag{{Name: "privacy", Description: "Privasi data pribadi"}},
			Contracts: http.RegisterContracts,
		}
	}),
)
