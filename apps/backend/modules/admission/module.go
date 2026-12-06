// Package admission owns admissions (SPMB): waves and tracks, applications with documents, selection and the hand-over
// of accepted applicants to people and roster, central admissions across a foundation's units included.
package admission

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "admission"

// Module is the admission module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily})
