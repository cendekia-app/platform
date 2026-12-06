// Package consolidation owns the foundation view: consolidated dashboards and finance across units, levies and
// cross-subsidies.
package consolidation

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "consolidation"

// Module is the consolidation module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
