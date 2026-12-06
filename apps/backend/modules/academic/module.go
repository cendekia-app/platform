// Package academic owns what is taught and when: curriculum and phases, subjects, teaching assignments and the
// timetable with rooms and clash checks.
package academic

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "academic"

// Module is the academic module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily})
