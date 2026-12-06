// Package entitlement owns which modules each unit may use: start and end dates, student caps, and read-only after
// a module lapses. Roadmap: EP-05.
package entitlement

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "entitlement"

// Module is the entitlement module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform})
