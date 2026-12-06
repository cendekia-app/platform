// Package accounting owns the institution's books: chart of accounts, journals posted from other modules, and ISAK 35
// financial statements.
package accounting

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "accounting"

// Module is the accounting module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
