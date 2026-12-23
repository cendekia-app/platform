// Package attendance owns daily and per-lesson attendance of students and staff, with the reasons (sick, permitted,
// absent, late) and corrections.
package attendance

import (
	"embed"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/adapters/http"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "attendance"

// Module is the attendance module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "people", "roster", "setting", "audit", "entitlement"}},
	fx.Provide(fx.Private, service),
	fx.Provide(fx.Annotate(func() flag.Definition {
		return flag.Definition{Key: "attendance.daily_register", Module: Name, Description: "Absensi harian dan rekap kelas", Client: true, RemoveBy: "v0.5.0"}
	}, fx.ResultTags(`group:"flags"`))),
	setting.ProvidePolicies(
		setting.KeyDef{Key: "attendance.calendar_confirmed", Module: Name, Type: "boolean", Default: false},
		setting.KeyDef{Key: "attendance.school_week", Module: Name, Type: "weekdays", MinItems: 1, MaxItems: 7, Default: []int32{1, 2, 3, 4, 5, 6}},
		setting.KeyDef{Key: "attendance.holidays", Module: Name, Type: "dates", Default: []value.Date{}, MaxItems: 366},
		setting.KeyDef{Key: "attendance.correction_school_days", Module: Name, Type: "integer", Default: int32(3), MinInteger: 1, MaxInteger: 10},
	),
	app.ProvideRoutes(http.Routes),
	app.ProvideMigrations(Name, migrations),
)
