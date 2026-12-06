// Package audit owns the tamper-evident audit trail: every write with actor, role, unit, time, source and old → new
// values, hash-chained per unit, plus the log of sensitive reads. Roadmap: EP-08.
package audit

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "audit"

// Module is the audit module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform})
