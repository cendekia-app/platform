// Package billing owns what each foundation owes Cendekia: contracts, active-student metering, semester invoices and
// their payment status, never the school's own money.
package billing

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "billing"

// Module is the billing module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform})
