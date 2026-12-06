// Package vocational owns vocational school duties: internships (PKL) with partner companies, competency tests and the
// teaching factory.
package vocational

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "vocational"

// Module is the vocational module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
