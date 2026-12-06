// Package org owns the organisation tree: foundation → institution → unit
// (yayasan → lembaga → satuan pendidikan; catalog PL02, F01). A unit (a TK,
// MI or MTs) is the tenant: every tenant row carries its unit_id. Every other
// module refers to these IDs.
package org

import (
	"embed"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/adapters/http"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "org"

//go:embed migrations/*.sql
var migrations embed.FS

// Module is the org module. Its levels list is the same for every unit, so its
// routes need no tenant.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Organisation API",
			Description: "The organisation tree: a foundation (yayasan) runs institutions, and each institution runs units " +
				"(TK, MI, MTs and so on). A unit is the tenant every other module's data belongs to.",
			Tags:     []*huma.Tag{{Name: "org", Description: "Foundations, institutions and units"}},
			Register: http.Register,
		}
	}),
	app.ProvideMigrations(Name, migrations),
)
