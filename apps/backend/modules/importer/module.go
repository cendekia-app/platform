// Package importer owns spreadsheet imports and list exports.
package importer

import (
	"context"
	"embed"
	"encoding/base64"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"

	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

const Name = "importer"

//go:embed migrations/*.sql
var migrations embed.FS

type inputs struct {
	fx.In
	Sources  []export.Source        `group:"export.sources"`
	Datasets []export.Dataset       `group:"export.datasets"`
	Checks   []export.Check         `group:"export.checks"`
	Flags    *flag.Store            `optional:"true"`
	Auth     authz.Authorizer       `optional:"true"`
	Accounts auth.Service           `optional:"true"`
	Access   access.Service         `optional:"true"`
	Core     entitlement.Service    `optional:"true"`
	Config   config.Config          `optional:"true"`
	Audit    audit.Service          `optional:"true"`
	Grades   roster.ImportGrades    `optional:"true"`
	People   people.Service         `optional:"true"`
	Roster   roster.Service         `optional:"true"`
	Pool     *pgxpool.Pool          `optional:"true"`
	Claims   document.UploadClaimer `optional:"true"`
	Objects  Objects                `optional:"true"`
	Queue    job.Queue              `optional:"true"`
	Clock    value.Clock            `optional:"true"`
}

var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"org", "auth", "access", "entitlement", "document", "people", "roster", "audit"}},
	app.ProvideMigrations(Name, migrations),
	app.ProvideOutbox(Name),
	fx.Provide(func(in inputs) retentionStore {
		return retentionStore{postgres.Store{Pool: in.Pool, Objects: in.Objects}}
	}),
	app.ProvideRoutes(func(in inputs) app.Routes {
		h := http.Handler{Grades: in.Grades, Roster: in.Roster}
		if in.Pool != nil && in.Claims != nil && in.People != nil && in.Roster != nil && in.Queue != nil && in.Clock != nil && in.Objects != nil {
			key, err := base64.StdEncoding.DecodeString(in.Config.ImporterDigestKey)
			if err != nil {
				key = nil
			}
			store := postgres.Store{
				Authority: postgres.Authority{Accounts: in.Accounts, Access: in.Access, Core: in.Core}, Pool: in.Pool, Claims: in.Claims, Objects: in.Objects,
				People: in.People, Roster: in.Roster,
				Audit: in.Audit, Clock: in.Clock, DigestKey: key,
			}
			h.Validation = &application.Validation{Repository: store, Queue: in.Queue, Clock: in.Clock}
			h.Register()
			if in.Auth != nil {
				slices.SortFunc(in.Sources, func(a, b export.Source) int { return strings.Compare(a.Name(), b.Name()) })
				h.Exports = &application.Exports{ExportStore: store, Auth: in.Auth, Sources: in.Sources, Queue: in.Queue, Copy: newSchoolCopy(in), JustVerified: auth.JustVerified}
				h.Exports.Register()
			}
		}
		return app.Routes{
			Module: Name, Title: "Cendekia Importer API",
			Description: "Bulk data in and out: spreadsheet templates, checked previews, all-or-nothing imports, the completeness of submitted data, and list exports to CSV and Excel.",
			Tags:        []*huma.Tag{{Name: "importer", Description: "Impor dan ekspor data"}},
			Contracts:   h.RegisterContracts,
		}
	}))

// copyFlag switches the school's own copy on for a unit (spec 0050).
const copyFlag = "importer.school_copy"

func newSchoolCopy(in inputs) *application.SchoolCopy {
	return &application.SchoolCopy{
		Records: postgres.Records{Pool: in.Pool}, Datasets: in.Datasets, Checks: in.Checks, Clock: in.Clock,
		On: func(ctx context.Context) (bool, error) {
			scope, ok := tenancy.From(ctx)
			if !ok || in.Flags == nil {
				return false, nil
			}
			on, err := in.Flags.Enabled(ctx, copyFlag, scope.Unit, false)
			if err != nil {
				return false, fmt.Errorf("read school copy flag: %w", err)
			}
			return on, nil
		},
	}
}

type retentionStore struct{ postgres.Store }

// Worker expires abandoned imports and retries pending file cleanup hourly.
var Worker = fx.Invoke(func(lc fx.Lifecycle, log *slog.Logger, clock value.Clock, store retentionStore) {
	var cancel context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		var ctx context.Context
		ctx, cancel = context.WithCancel(context.Background())
		go func() {
			defer close(done)
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			for {
				if err := store.Sweep(ctx, clock.Now()); err != nil && ctx.Err() == nil {
					log.ErrorContext(ctx, "import retention failed")
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}()
		return nil
	}, OnStop: func(ctx context.Context) error {
		cancel()
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}})
})
