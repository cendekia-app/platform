// Package pkbm owns community learning centres (PKBM): Paket A, B and C programmes with rolling intake and tutors per
// session.
package pkbm

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "pkbm"

// Module is the pkbm module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
