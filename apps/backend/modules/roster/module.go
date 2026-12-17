// Package roster owns how a unit is organised in time: school years, semesters, levels, class groups with homeroom
// teachers, and which student is in which class. Roadmap: EP-06.
package roster

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "roster"

// Module exposes the roster contracts. Operations answer 501 until their stories land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access", "org", "people"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Roster API",
			Description: "How a unit is organised in time: school years and semesters, grade levels, " +
				"class groups (rombel) with homeroom teachers, and each student's class placement.",
			Tags:      []*huma.Tag{{Name: "roster", Description: "School years, class groups and enrolments"}},
			Contracts: http.RegisterContracts,
		}
	}),
)
