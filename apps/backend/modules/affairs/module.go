// Package affairs owns student affairs (kesiswaan): discipline points, counselling notes with restricted access, clubs,
// achievements and the school health room.
package affairs

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "affairs"

// Module is the affairs module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily})
