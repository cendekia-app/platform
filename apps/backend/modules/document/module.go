// Package document owns files and generated documents: uploads to object storage, letterhead, and PDFs such as
// passbooks and closing reports. Roadmap: EP-12.
package document

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "document"

// Module declares upload contracts. It does not issue signed URLs yet.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"org", "access"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Document API", Description: "Temporary uploads for units and the console.",
			Tags: []*huma.Tag{{Name: Name, Description: "Document uploads"}}, Contracts: http.RegisterContracts}
	}))
