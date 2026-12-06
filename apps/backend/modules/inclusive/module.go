// Package inclusive owns inclusive education: needs assessments, individual learning plans and accommodations per
// student.
package inclusive

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "inclusive"

// Module is the inclusive module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
