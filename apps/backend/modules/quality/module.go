// Package quality owns quality and leadership: school plans and budgets (RKAS, BOSP), supervision, self-evaluation and
// the foundation's strategic planning.
package quality

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "quality"

// Module is the quality module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily})
