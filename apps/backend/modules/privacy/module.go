// Package privacy owns UU PDP duties: privacy notices per foundation, consent per purpose, and data subject
// requests with their deadlines. Roadmap: EP-08.
package privacy

import (
	"context"
	"embed"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/org"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "privacy"

//go:embed migrations/*.sql
var migrations embed.FS

type dependencies struct {
	fx.In
	Config    config.Config
	Console   db.ConsolePool
	Org       org.Service `optional:"true"`
	Pool      *pgxpool.Pool
	Clock     value.Clock
	Audit     audit.Service    `optional:"true"`
	People    people.Service   `optional:"true"`
	Roles     RoleReferences   `optional:"true"`
	Documents document.Service `optional:"true"`
}

func newConsent(d dependencies) *application.Consent {
	if !d.Config.PrivacyEnabled || !d.Config.PrivacyConsentEnabled || d.Roles == nil {
		return &application.Consent{}
	}
	store := postgres.Consent{Pool: d.Pool, Audit: d.Audit, Documents: d.Documents}
	return &application.Consent{Store: store, Clock: d.Clock, People: d.People, Roles: d.Roles}
}

type service struct{ *application.Consent }

func (service) CriticalIncidents(context.Context, value.ID, value.Date, value.Date) ([]IncidentSummary, error) {
	return nil, errors.New("privacy: incidents unavailable")
}

// Module serves privacy operations and the child-specific consent check.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "org", "people", "document"}},
	app.ProvideMigrations(Name, migrations), app.ProvideOutbox(Name),
	fx.Provide(fx.Private, newConsent),
	fx.Provide(func(c *application.Consent) Service { return service{c} }),
	app.ProvideRoutes(func(consent *application.Consent, d dependencies) app.Routes {
		register := postgres.Register{Hours: d.Config.PrivacyResponseHours, Pool: d.Pool, Console: d.Console.Pool, Clock: d.Clock, People: d.People, Org: d.Org, Audit: d.Audit}
		return app.Routes{
			Module: Name, Title: "Cendekia Privacy API",
			Description: "UU PDP duties for each foundation: privacy notices, guardian consent per purpose, data subject " +
				"requests tracked against their due time, and personal data breach incidents with their notices.",
			Tags:      []*huma.Tag{{Name: "privacy", Description: "Privasi data pribadi"}},
			Contracts: http.Handler{Requests: register, RequestsEnabled: d.Config.PrivacyRequestsEnabled, Consent: consent, Register: register, Enabled: d.Config.PrivacyEnabled, ConsentEnabled: d.Config.PrivacyConsentEnabled}.RegisterContracts,
		}
	}),
)
