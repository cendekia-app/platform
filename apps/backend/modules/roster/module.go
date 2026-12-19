// Package roster owns how a unit is organised in time: school years, semesters, levels, class groups with homeroom
// teachers, and which student is in which class. Roadmap: EP-06.
package roster

import (
	"embed"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "roster"

//go:embed migrations/*.sql
var migrations embed.FS

// Module exposes the roster contracts. Operations answer 501 until their stories land and the request authorizer
// (spec 0005, ST-04.1) exists: the school year use cases are built but not yet served.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access", "org", "people"}},
	fx.Provide(
		fx.Private,
		fx.Annotate(postgres.NewSchoolYearStore, fx.As(new(application.SchoolYearStore))),
		application.NewSchoolYears,
	),
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Roster API",
			Description: "How a unit is organised in time: school years and semesters, grade levels, " +
				"class groups (rombel) with homeroom teachers, and each student's class placement.",
			Tags:             []*huma.Tag{{Name: "roster", Description: "School years, class groups and enrolments"}},
			Contracts:        http.RegisterContracts,
			WriteConventions: true,
		}
	}),
	app.ProvideMigrations(Name, migrations),
)
