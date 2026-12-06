// Package tahfizh owns Quran memorisation: targets, deposits (setoran), revision (murajaah) and tests per student.
package tahfizh

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "tahfizh"

// Module is the tahfizh module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
