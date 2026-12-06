// Package diniyah owns madrasah diniyah: its own levels, classes, subjects and report cards alongside the formal
// school.
package diniyah

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "diniyah"

// Module is the diniyah module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
