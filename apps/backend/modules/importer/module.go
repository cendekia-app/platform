// Package importer owns bulk data in and out: spreadsheet templates, validated previews, all-or-nothing imports and
// list exports. Roadmap: EP-07.
package importer

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "importer"

// Module is the importer module. Its operations are contract stubs until their stories land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"org"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Importer API",
			Description: "Bulk data in and out: spreadsheet templates, checked previews, all-or-nothing imports, the " +
				"completeness of submitted data, and list exports to CSV and Excel.",
			Tags:      []*huma.Tag{{Name: "importer", Description: "Impor dan ekspor data"}},
			Contracts: http.RegisterContracts,
		}
	}),
)
