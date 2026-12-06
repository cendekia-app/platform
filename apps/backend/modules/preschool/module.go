// Package preschool owns preschool care: drop-off and pick-up, daily notes to guardians and developmental observations.
package preschool

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "preschool"

// Module is the preschool module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
