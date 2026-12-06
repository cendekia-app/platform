// Package course owns courses (LKP, bimbel): programmes, cohorts, sessions and certificates.
package course

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "course"

// Module is the course module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
