// Package attendance owns daily and per-lesson attendance of students and staff, with the reasons (sick, permitted,
// absent, late) and corrections.
package attendance

import (
	"embed"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/adapters/http"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "attendance"

// Module is the attendance module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily},
	app.ProvideRoutes(http.Routes),
	app.ProvideMigrations(Name, migrations),
)
