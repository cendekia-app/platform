// Package procurement owns buying and keeping goods: requests, purchase orders, receipts, inventory and asset
// maintenance.
package procurement

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "procurement"

// Module is the procurement module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
