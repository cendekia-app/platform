// Package coop owns the cooperative and school shop: members, member savings, sales of uniforms and books, and profit
// sharing.
package coop

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "coop"

// Module is the coop module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
