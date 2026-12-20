// Package app is the module system of the backend, built on uber-go/fx. A
// module is an fx module: it provides its own constructors (privately unless
// another module may use them), gets a database pool for its own schema, and
// contributes its HTTP routes and migrations to the kernel through value
// groups. The kernel (Kernel) owns everything shared: config, logging, the
// event bus, the job queue, feature flags and the HTTP server.
package app

import (
	"context"
	"io/fs"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
)

// Routes is one module's HTTP API. The kernel mounts it under /api/v1/<Module>
// and writes its OpenAPI document to the module's openapi.yaml.
type Routes struct {
	// Module is the module's name, which is also its URL segment.
	Module string
	// Title names the module's OpenAPI document, and Description says what the
	// module is for.
	Title, Description string
	// Tags groups the module's operations; every tag an operation uses must be
	// listed here with a description.
	Tags []*huma.Tag
	// Tenant requires the unit header on every operation, resolves the
	// caller's tenancy.Scope and puts it in the request context for
	// db.InTenantBatch.
	Tenant bool
	// Foundation requires a read-only foundation scope for every registered operation.
	Foundation bool
	// Register adds the module's operations to api. Paths are relative to the
	// module's base path, for example "/savings/accounts/{accountId}".
	Register func(api huma.API)
	// Contracts registers protected placeholders alongside live operations.
	Contracts func(Contracts)
	// WriteConventions documents version conflicts and idempotent replays.
	WriteConventions bool
}

// Migration is one schema's goose migrations.
type Migration struct {
	Schema string
	FS     fs.FS
}

// RoutesIn collects every module's Routes.
type RoutesIn struct {
	fx.In
	All []Routes `group:"routes"`
}

// Outbox names a schema whose outbox table the worker's relay drains.
type Outbox struct{ Schema string }

// OutboxesIn collects every schema with an outbox.
type OutboxesIn struct {
	fx.In
	All []Outbox `group:"outboxes"`
}

// MigrationsIn collects every schema's migrations.
type MigrationsIn struct {
	fx.In
	All []Migration `group:"migrations"`
}

// Module declares a module from its manifest. The name is also its database
// schema, URL segment and log field. Any constructor in opts that asks for a
// *pgxpool.Pool gets the module's own pool, whose search_path is its schema;
// no other module can reach it. Provide with fx.Private what other modules
// must not use, and without it what contract.go exports.
func Module(m Manifest, opts ...fx.Option) Unit {
	return Unit{Option: module(m.Name, append(opts, fx.Supply(fx.Annotated{Group: "manifests", Target: m}))...), Manifest: m}
}

func module(name string, opts ...fx.Option) fx.Option {
	return fx.Module(name, append([]fx.Option{fx.Provide(fx.Private, poolFor(name))}, opts...)...)
}

// ProvideRoutes registers a constructor that returns the module's Routes; its
// parameters are injected like any other constructor's.
func ProvideRoutes(constructor any) fx.Option {
	return fx.Provide(fx.Annotate(constructor, fx.ResultTags(`group:"routes"`)))
}

// ProvideMigrations registers schema's migrations: the "migrations" directory
// of an embedded FS.
func ProvideMigrations(schema string, embedded fs.FS) fx.Option {
	return fx.Supply(fx.Annotated{Group: "migrations", Target: Migration{Schema: schema, FS: migrationsDir(embedded)}})
}

// ProvideOutbox registers schema's outbox table with the worker's relay. The
// schema's migrations must grant cendekia_relay access to it (see finance).
func ProvideOutbox(schema string) fx.Option {
	return fx.Supply(fx.Annotated{Group: "outboxes", Target: Outbox{Schema: schema}})
}

// migrationsDir returns the "migrations" directory of an embedded FS. It
// panics on a missing directory, which can only happen at build time.
func migrationsDir(embedded fs.FS) fs.FS {
	sub, err := fs.Sub(embedded, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

// poolFor returns the constructor of schema's connection pool. The pool
// connects lazily, so commands that never query (openapi) never connect.
func poolFor(schema string) func(context.Context, fx.Lifecycle, config.Config) (*pgxpool.Pool, error) {
	return func(ctx context.Context, lc fx.Lifecycle, cfg config.Config) (*pgxpool.Pool, error) {
		pool, err := db.OpenPool(ctx, cfg.DatabaseURL, schema, cfg.DBMaxConns)
		if err != nil {
			return nil, err
		}
		lc.Append(fx.StopHook(pool.Close))
		return pool, nil
	}
}
