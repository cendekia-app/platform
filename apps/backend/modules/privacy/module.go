// Package privacy owns UU PDP duties: privacy notices per foundation, consent per purpose, and data subject
// requests with their deadlines. Roadmap: EP-08.
package privacy

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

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
	Targets   org.ConsoleTargets `optional:"true"`
	Config    config.Config
	Console   db.ConsolePool `optional:"true"`
	Org       org.Service    `optional:"true"`
	Pool      *pgxpool.Pool
	Clock     value.Clock
	Audit     audit.Service          `optional:"true"`
	People    people.Service         `optional:"true"`
	Roles     RoleReferences         `optional:"true"`
	Documents document.UploadClaimer `optional:"true"`
}

func newConsent(d dependencies) *application.Consent {
	if !d.Config.PrivacyEnabled || !d.Config.PrivacyConsentEnabled {
		return &application.Consent{}
	}
	store := postgres.Consent{Pool: d.Pool, People: d.People, Clock: d.Clock, Audit: d.Audit, Documents: d.Documents}
	if d.Roles == nil {
		d.Roles = store
	}
	return &application.Consent{Store: store, Clock: d.Clock, People: d.People, Roles: d.Roles}
}

type service struct {
	*application.Consent
	console *pgxpool.Pool
}

func (s service) CriticalIncidents(ctx context.Context, f value.ID, from, to value.Date) (out []IncidentSummary, err error) {
	if s.console == nil {
		return nil, errors.New("privacy: no console database")
	}
	err = db.InConsoleTx(ctx, s.console, func(tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `SELECT id,detected_at,closed_at,severity FROM privacy.incident WHERE foundation_id=$1 AND severity='critical'
 AND (detected_at AT TIME ZONE 'Asia/Jakarta')::date BETWEEN $2 AND $3 ORDER BY detected_at,id`, f, from, to)
		if e != nil {
			return fmt.Errorf("critical incidents: %w", e)
		}
		out, e = pgx.CollectRows(rows, pgx.RowToStructByPos[IncidentSummary])
		if e != nil {
			return fmt.Errorf("critical incidents: %w", e)
		}
		return nil
	})
	return out, err
}

// Module serves privacy operations and the child-specific consent check.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "org", "people", "document"}},
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations), app.ProvideOutbox(Name),
	fx.Provide(fx.Private, newConsent),
	fx.Provide(func(c *application.Consent, d dependencies) Service {
		return service{c, d.Console.Pool}
	}, func(d dependencies) ChildProcessing {
		return postgres.ChildProcessing{Consent: postgres.Consent{Pool: d.Pool}, People: d.People, Clock: d.Clock, Enabled: d.Config.PrivacyEnabled && d.Config.PrivacyConsentEnabled}
	}),
	app.ProvideRoutes(func(consent *application.Consent, d dependencies) app.Routes {
		register := postgres.Register{Hours: d.Config.PrivacyResponseHours, Pool: d.Pool, Console: d.Console.Pool, Clock: d.Clock, People: d.People, Org: d.Org, Audit: d.Audit}
		return app.Routes{
			Module: Name, Title: "Cendekia Privacy API",
			Description: "UU PDP duties for each foundation: privacy notices, guardian consent per purpose, data subject " +
				"requests tracked against their due time, and personal data breach incidents with their notices.",
			Tags:      []*huma.Tag{{Name: "privacy", Description: "Privasi data pribadi"}},
			Contracts: http.Handler{Incidents: incidents(d), Requests: register, RequestsEnabled: d.Config.PrivacyRequestsEnabled, Consent: consent, Register: register, Enabled: d.Config.PrivacyEnabled, ConsentEnabled: d.Config.PrivacyConsentEnabled}.RegisterContracts,
		}
	}),
)

// incidents is nil without a console database and an audit trail, which leaves the operations unavailable.
func incidents(d dependencies) http.IncidentStore {
	if d.Console.Pool == nil || d.Targets == nil || d.Audit == nil {
		return nil
	}
	return postgres.Incidents{Pool: d.Console.Pool, Clock: d.Clock, Target: d.Targets.CheckTarget, Audit: recordIncident(d.Audit)}
}

func recordIncident(log audit.Service) func(context.Context, pgx.Tx, string, value.ID, map[string]string, map[string]string) error {
	return func(ctx context.Context, tx pgx.Tx, action string, id value.ID, before, after map[string]string) error {
		target := "privacy.incident"
		if action == "privacy.incident_notice.send" {
			target = "privacy.incident_notice"
		}
		entry := audit.Entry{Action: action, TargetType: target, TargetID: id}
		names := make([]string, 0, len(after))
		for name := range after {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			if before[name] == after[name] {
				continue
			}
			change := audit.Change{Field: name, Secret: name == "summary"}
			var err error
			if change.Old, err = json.Marshal(before[name]); err != nil {
				return fmt.Errorf("encode incident audit: %w", err)
			}
			if change.New, err = json.Marshal(after[name]); err != nil {
				return fmt.Errorf("encode incident audit: %w", err)
			}
			entry.Changes = append(entry.Changes, change)
		}
		return log.Record(ctx, tx, entry)
	}
}
