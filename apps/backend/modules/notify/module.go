// Package notify owns telling people what needs their attention: in-app and email notifications, delivery status
// and bounces. Roadmap: EP-17.
package notify

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/notify/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "notify"

// Module is the notify module. Its operations are contract stubs until ST-17.3 and ST-17.4 land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "auth", "org", "people"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Notify API",
			Description: "Each staff member's inbox of notices, the unit's email delivery log with retry, and the " +
				"endpoint where the email provider reports delivery events.",
			Tags:      []*huma.Tag{{Name: "notify", Description: "Notifikasi"}},
			Contracts: http.RegisterContracts,
		}
	}),
)
