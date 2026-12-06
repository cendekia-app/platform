// Package grading owns the gradebook and report cards: assessments, scores, remedial, descriptions, promotion and
// graduation decisions.
package grading

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "grading"

// Module is the grading module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily})
