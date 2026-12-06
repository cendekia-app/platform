// Package hr owns staff employment: positions, contracts and appointment letters, leave, and teacher certification
// records.
package hr

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "hr"

// Module is the hr module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
