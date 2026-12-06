// Package search owns finding things across modules: one search box and the cross-module task inbox, both filtered by
// the person's permissions.
package search

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "search"

// Module is the search module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform})
