// Package importer owns spreadsheet imports and list exports.
package importer

import (
	"embed"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

const Name = "importer"

//go:embed migrations/*.sql
var migrations embed.FS

type inputs struct {
	fx.In
	Units   org.Service            `optional:"true"`
	People  people.Service         `optional:"true"`
	Roster  roster.Service         `optional:"true"`
	Pool    *pgxpool.Pool          `optional:"true"`
	Claims  document.UploadClaimer `optional:"true"`
	Objects Objects                `optional:"true"`
	Queue   job.Queue              `optional:"true"`
	Clock   value.Clock            `optional:"true"`
}

var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"org", "document", "people", "roster"}},
	app.ProvideMigrations(Name, migrations),
	app.ProvideRoutes(func(in inputs) app.Routes {
		h := http.Handler{Units: in.Units, Roster: in.Roster}
		if in.Pool != nil && in.Claims != nil && in.People != nil && in.Roster != nil && in.Queue != nil && in.Clock != nil && in.Objects != nil {
			store := postgres.Store{
				Pool: in.Pool, Claims: in.Claims, Objects: in.Objects,
				People: in.People, Roster: in.Roster,
			}
			h.Validation = &application.Validation{Repository: store, Queue: in.Queue, Clock: in.Clock}
			h.Register()
		}
		return app.Routes{
			Module: Name, Title: "Cendekia Importer API",
			Description: "Bulk data in and out: spreadsheet templates, checked previews, all-or-nothing imports, the completeness of submitted data, and list exports to CSV and Excel.",
			Tags:        []*huma.Tag{{Name: "importer", Description: "Impor dan ekspor data"}},
			Contracts:   h.RegisterContracts,
		}
	}))
