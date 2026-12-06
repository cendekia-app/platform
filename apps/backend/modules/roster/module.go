// Package roster owns how a unit is organised in time: school years, semesters, levels, class groups with homeroom
// teachers, and which student is in which class. Roadmap: EP-06.
package roster

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "roster"

// Module is the roster module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation})
