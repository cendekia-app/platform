// Package canteen owns the canteen: stalls, menus, sales by card or student balance, and guardian spending limits.
package canteen

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "canteen"

// Module is the canteen module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
