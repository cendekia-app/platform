// Package setting owns typed policy settings per unit with effective dates, custom fields and gap-free document
// numbering formats. Roadmap: EP-09.
package setting

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "setting"

// Module is the setting module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform})
