// Package administration owns the administration office (tata usaha): incoming and outgoing letters, graduation
// documents, the archive and master registers.
package administration

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "administration"

// Module is the administration module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily})
