package app

import (
	"cmp"
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Kernel provides what every module may inject: config.Config, *slog.Logger,
// value.Clock, event.Bus, job.Queue and *flag.Store, plus the root
// http.Handler built from every module's Routes. ctx is the command's context:
// building the application (opening pools, migrating) stops when it is
// cancelled. fx logs its wiring at debug level.
func Kernel(ctx context.Context, cfg config.Config, log *slog.Logger) fx.Option {
	return fx.Options(
		fx.WithLogger(func() fxevent.Logger {
			l := &fxevent.SlogLogger{Logger: log}
			l.UseLogLevel(slog.LevelDebug)
			return l
		}),
		fx.Supply(cfg, log, fx.Annotate(ctx, fx.As(new(context.Context)))),
		fx.Provide(
			func(ctx context.Context, lc fx.Lifecycle, c config.Config) (db.ConsolePool, error) {
				pool, err := db.OpenConsolePool(ctx, c.ConsoleDatabaseURL, c.DBMaxConns)
				if err == nil && pool.Pool != nil {
					lc.Append(fx.StopHook(pool.Pool.Close))
				}
				return pool, err
			},
			func() value.Clock { return value.SystemClock{} },
			fx.Annotate(event.NewLocalBus, fx.As(new(event.Bus))),
			fx.Annotate(job.NewLocalQueue, fx.As(new(job.Queue))),
			NewHandler,
		),
		fx.Supply(fx.Annotated{Group: "migrations", Target: Migration{Schema: tenancy.Schema, FS: tenancy.Migrations()}}),
		module(flag.Schema,
			fx.Provide(flag.NewStore),
			fx.Supply(fx.Annotated{Group: "migrations", Target: Migration{Schema: flag.Schema, FS: flag.Migrations()}}),
		),
	)
}

// Serve starts the HTTP server when the application starts.
var Serve = fx.Invoke(serveHTTP)

// Migrate applies every schema's migrations while the application is built.
var Migrate = fx.Invoke(func(ctx context.Context, in MigrationsIn, cfg config.Config, log *slog.Logger) error {
	// Tenancy first: every policy calls its functions. Then by schema, so runs are repeatable.
	all := slices.Clone(in.All)
	slices.SortFunc(all, func(a, b Migration) int {
		first := func(m Migration) int {
			if m.Schema == tenancy.Schema {
				return 0
			}
			return 1
		}
		return cmp.Or(cmp.Compare(first(a), first(b)), strings.Compare(a.Schema, b.Schema))
	})
	for _, m := range all {
		if err := db.Migrate(ctx, cfg.DatabaseURL, m.Schema, m.FS); err != nil {
			return err
		}
		log.Info("migrated", "schema", m.Schema)
	}
	return nil
})

// OpenAPI writes every module's OpenAPI document under root.
func OpenAPI(root string) fx.Option {
	return fx.Invoke(func(in RoutesIn) error { return WriteOpenAPI(root, in.All) })
}

// Handler hands the root handler to tests that drive the API in process.
func Handler(out *http.Handler) fx.Option { return fx.Populate(out) }
