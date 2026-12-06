// Package people owns the people a school works with: students with their status history, guardians linked across
// units, and staff with their positions. Roadmap: EP-06.
package people

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "people"

// Module is the people module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation})
