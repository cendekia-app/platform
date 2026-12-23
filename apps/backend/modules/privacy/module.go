// Package privacy owns UU PDP duties: privacy notices per foundation, consent per purpose, and data subject
// requests with their deadlines. Roadmap: EP-08.
package privacy

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/adapters/postgres"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "privacy"

//go:embed migrations/*.sql
var migrations embed.FS

// Module is the privacy module. Consent, requests and notices are contract stubs until ST-08.3 and its siblings land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "org", "people", "document"}},
	app.ProvideRoutes(func(in incidentIn) app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Privacy API",
			Description: "UU PDP duties for each foundation: privacy notices, guardian consent per purpose, data subject " +
				"requests tracked against their due time, and personal data breach incidents with their notices.",
			Tags:      []*huma.Tag{{Name: "privacy", Description: "Privasi data pribadi"}},
			Contracts: func(c app.Contracts) { http.RegisterContracts(c, incidents(in)) },
		}
	}),
	app.ProvideMigrations(Name, migrations),
)

type incidentIn struct {
	fx.In
	Console db.ConsolePool     `optional:"true"`
	Clock   value.Clock        `optional:"true"`
	Targets org.ConsoleTargets `optional:"true"`
	Audit   audit.Service      `optional:"true"`
}

// incidents is nil without a console database and an audit trail, which leaves the operations unavailable.
func incidents(in incidentIn) http.IncidentStore {
	if in.Console.Pool == nil || in.Clock == nil || in.Targets == nil || in.Audit == nil {
		return nil
	}
	return postgres.Incidents{Pool: in.Console.Pool, Clock: in.Clock, Target: in.Targets.CheckTarget, Audit: recordIncident(in.Audit)}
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
