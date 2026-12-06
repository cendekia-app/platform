// Package transport owns school transport: routes, vehicles, riders and pick-up records.
package transport

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "transport"

// Module is the transport module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
