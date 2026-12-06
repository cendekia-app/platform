// Package notify owns telling people what needs their attention: in-app and email notifications, delivery status
// and bounces. Roadmap: EP-17.
package notify

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "notify"

// Module is the notify module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform})
