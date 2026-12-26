// Package procurement owns buying and keeping goods: requests, purchase orders, receipts, inventory and asset
// maintenance.
package procurement

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "procurement"

// Module serves purchasing and inventory under independent flags.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "org", "people"}}, app.ProvideRoutes(http.Routes))
