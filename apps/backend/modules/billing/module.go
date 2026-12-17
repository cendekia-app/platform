// Package billing owns what each foundation owes Cendekia: plans, contracts,
// active-student metering, semester invoices and their payment status, and the
// prepaid credit for AI, WhatsApp and SMS with its append-only entries and
// bank-transfer top-ups (spec 0032). It never holds the school's own money.
package billing

import (
	"embed"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "billing"

//go:embed migrations/*.sql
var migrations embed.FS

// Module provides credit operations to other modules. HTTP routes remain contract stubs.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "org", "audit"}},
	app.ProvideMigrations(Name, migrations),
	fx.Provide(fx.Private, fx.Annotate(postgres.NewEntries, fx.As(new(application.Entries)))),
	fx.Provide(fx.Annotate(application.NewCredits, fx.As(new(Credits)))),
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Billing API",
			Description: "Plans and prepaid credit. A foundation's credit pays for AI, WhatsApp and SMS at cost; schools " +
				"ask for a top-up, transfer the money and Cendekia staff record it once it arrives. No payment gateway.",
			Tags:      []*huma.Tag{{Name: "billing", Description: "Langganan dan kredit layanan"}},
			Contracts: http.RegisterContracts,
		}
	}),
)
