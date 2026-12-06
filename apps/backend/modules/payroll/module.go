// Package payroll owns pay: components, per-lesson pay, PPh 21 and BPJS deductions, payslips and bank transfer files.
package payroll

import "github.com/cendekia-app/platform/apps/backend/kernel/app"

// Name is the module's name: its database schema, URL segment and log field.
const Name = "payroll"

// Module is the payroll module. pnpm new:resource adds its layers and routes,
// pnpm new:migration its tables.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack})
