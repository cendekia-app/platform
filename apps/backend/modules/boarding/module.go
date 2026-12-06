// Package boarding owns boarding life: dormitories and rooms, caretakers, leave permits, prayer attendance and the
// health post.
package boarding

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "boarding"

// Module is the boarding module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
