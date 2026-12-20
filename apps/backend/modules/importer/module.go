// Package importer owns bulk data in and out: spreadsheet templates, validated previews, all-or-nothing imports and
// list exports. Roadmap: EP-07.
package importer

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "importer"

// Module is the importer module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"org"}})
