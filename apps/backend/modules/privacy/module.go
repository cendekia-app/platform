// Package privacy owns UU PDP duties: privacy notices per foundation, consent per purpose, and data subject
// requests with their deadlines. Roadmap: EP-08.
package privacy

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "privacy"

// Module is the privacy module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform})
