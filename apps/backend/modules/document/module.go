// Package document owns files and generated documents: uploads to object storage, letterhead, and PDFs such as
// passbooks and closing reports. Roadmap: EP-12.
package document

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "document"

// Module is the document module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform})
