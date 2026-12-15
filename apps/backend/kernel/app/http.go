package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/google/uuid"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// apiVersion is the version in every module's OpenAPI document.
const apiVersion = "0.1.0"

// HandlerIn is what the root HTTP handler is built from.
type HandlerIn struct {
	fx.In
	Config config.Config
	Log    *slog.Logger
	Routes []Routes `group:"routes"`
	// APIMiddleware wraps every route under /api/, for example authentication.
	APIMiddleware []server.Middleware `group:"api_middleware"`
	// Resolver decides each tenant request's scope; the access module provides
	// it. The server does not start without one if any route is Tenant.
	Resolver tenancy.Resolver `optional:"true"`
}

// NewHandler returns the root handler: /health and /version, then every
// module's operations under /api/v1/<module> behind the API middleware.
func NewHandler(in HandlerIn) (http.Handler, error) {
	router := server.NewRouter(server.Options{
		Unit: "api", Version: in.Config.Version, Timeout: in.Config.ReqTimeout,
		CORSOrigins: in.Config.CORSOrigins, Log: in.Log, APIMiddleware: in.APIMiddleware,
	})
	if in.Resolver == nil && slices.ContainsFunc(in.Routes, func(r Routes) bool { return r.Tenant || r.Contracts != nil }) {
		return nil, errors.New("a module has tenant routes but no module provides tenancy.Resolver (add access)")
	}
	cfg := humaConfig("Cendekia API", "")
	api := humago.New(router.API(), cfg)
	if err := mountAll(api, in.Routes, tenant(in.Resolver, in.Log)); err != nil {
		return nil, err
	}
	return router, nil
}

// WriteOpenAPI writes each module's OpenAPI document to
// <root>/<name>/openapi.yaml (root is the modules folder), the input of the generated
// TypeScript client and of the contract linter.
func WriteOpenAPI(root string, routes []Routes) error {
	for _, r := range routes {
		cfg := humaConfig(r.Title, "/api/v1/"+r.Module)
		cfg.Info.Description, cfg.Tags = r.Description, r.Tags
		api := humago.New(http.NewServeMux(), cfg)
		if err := mountAll(api, []Routes{r}, nil); err != nil {
			return err
		}
		describeSchemas(api.OpenAPI().Components.Schemas)
		doc, err := api.OpenAPI().YAML()
		if err != nil {
			return fmt.Errorf("openapi %s: %w", r.Module, err)
		}
		dir := filepath.Join(root, r.Module)
		if _, err := os.Stat(dir); err != nil {
			return fmt.Errorf("openapi %s: want a module folder %s: %w", r.Module, dir, err)
		}
		header := "# Generated from the Go code by `api openapi`. Do not edit.\n"
		if err := os.WriteFile(filepath.Join(dir, "openapi.yaml"), append([]byte(header), doc...), 0o600); err != nil {
			return fmt.Errorf("openapi %s: %w", r.Module, err)
		}
	}
	return nil
}

// describer is a model that describes itself in the OpenAPI document. Models
// implement it with plain Go, so they need not import Huma.
type describer interface{ SchemaDescription() string }

// describeSchemas sets each component schema's description from its Go type.
func describeSchemas(reg huma.Registry) {
	for name, s := range reg.Map() {
		t := reg.TypeFromRef("#/components/schemas/" + name)
		if t == nil || s.Description != "" {
			continue
		}
		if d, ok := reflect.New(t).Elem().Interface().(describer); ok {
			s.Description = d.SchemaDescription()
		}
	}
}

// humaConfig returns the shared Huma configuration. The server serves no docs
// UI and no JSON Schema links; the OpenAPI documents are generated files.
func humaConfig(title, serverURL string) huma.Config {
	cfg := huma.DefaultConfig(title, apiVersion)
	cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
	cfg.CreateHooks = nil
	if serverURL != "" {
		cfg.Servers = []*huma.Server{{URL: serverURL}}
	}
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"clerk": {
			Type: "http", Scheme: "bearer", BearerFormat: "JWT",
			Description: "Clerk session token, a JWT verified against Clerk's JWKS following RFC8725.",
		},
	}
	// IDs are UUIDs and Dates are YYYY-MM-DD strings on the wire.
	cfg.Components.Schemas.RegisterTypeAlias(reflect.TypeFor[uuid.UUID](), reflect.TypeFor[string]())
	cfg.Components.Schemas.RegisterTypeAlias(reflect.TypeFor[value.Date](), reflect.TypeFor[string]())
	return cfg
}

// tenantMiddleware wraps the operations of a tenant module.
type tenantMiddleware func(api huma.API) func(huma.Context, func(huma.Context))

// mountAll adds every module's operations to api, sorted by module name so the
// generated documents are stable. When serving, paths get /api/v1/<module> and
// tenant modules get mw; a document needs neither (mw is nil).
func mountAll(api huma.API, routes []Routes, mw tenantMiddleware) error {
	routes = slices.Clone(routes)
	slices.SortFunc(routes, func(a, b Routes) int { return strings.Compare(a.Module, b.Module) })
	for i, r := range routes {
		if r.Module == "" || (r.Register == nil && r.Contracts == nil) {
			return fmt.Errorf("routes %d: module and route registration are required", i)
		}
		if i > 0 && routes[i-1].Module == r.Module {
			return fmt.Errorf("routes: module %q registered twice", r.Module)
		}
		group := func(unit bool) *huma.Group {
			var grp *huma.Group
			if mw != nil {
				grp = huma.NewGroup(api, "/api/v1/"+r.Module)
			} else {
				grp = huma.NewGroup(api)
			}
			grp.UseSimpleModifier(func(o *huma.Operation) {
				o.Security = []map[string][]string{{"clerk": {}}}
			})
			if unit {
				grp.UseSimpleModifier(documentTenant)
				if mw != nil {
					grp.UseMiddleware(mw(api))
				}
			}
			return grp
		}
		if r.Register != nil {
			r.Register(group(r.Tenant))
		}
		if r.Contracts != nil {
			// No production authorizer yet. Never turn membership alone into a grant.
			r.Contracts(Contracts{Global: group(false), Unit: group(true)})
		}
	}
	return nil
}

// documentTenant adds the unit header to an operation's document.
// Huma may run a group's modifiers more than once per operation, so it adds
// the header only once.
func documentTenant(o *huma.Operation) {
	if slices.ContainsFunc(o.Parameters, func(p *huma.Param) bool { return p.In == "header" && p.Name == tenancy.Header }) {
		return
	}
	o.Parameters = append(o.Parameters, &huma.Param{
		Name: tenancy.Header, In: "header", Required: true,
		Description: "The unit (tenant) the request acts on. The caller must be allowed to act on it.",
		Schema:      &huma.Schema{Type: "string", Format: "uuid", MaxLength: new(36)},
		Example:     "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69",
	})
}

// tenant resolves each request's tenancy.Scope from the signed-in subject and
// the unit header, or rejects the request before it reaches the operation. An
// unknown unit and a unit the subject does not belong to get the same 403, so
// unit IDs cannot be probed. A read-only scope may only read; row-level
// security refuses its writes too.
func tenant(r tenancy.Resolver, log *slog.Logger) tenantMiddleware {
	return func(api huma.API) func(huma.Context, func(huma.Context)) {
		return func(ctx huma.Context, next func(huma.Context)) {
			unit, err := value.ParseID(ctx.Header(tenancy.Header))
			if err != nil {
				_ = huma.WriteErr(api, ctx, http.StatusBadRequest, "Unit belum dipilih")
				return
			}
			subject, ok := tenancy.SubjectFrom(ctx.Context())
			if !ok {
				_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Silakan masuk terlebih dahulu")
				return
			}
			rctx := ctx.Context()
			write := ctx.Method() != http.MethodGet && ctx.Method() != http.MethodHead
			if write {
				rctx = tenancy.WithFresh(rctx) // a removed member never writes, even within the cache TTL
			}
			scope, err := r.Resolve(rctx, subject, unit)
			switch {
			case errors.Is(err, tenancy.ErrForbidden):
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "Anda tidak memiliki akses ke unit ini")
				return
			case err != nil:
				log.ErrorContext(ctx.Context(), "resolve tenancy scope", "error", err)
				_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar")
				return
			case !scope.Write && write:
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "Anda hanya dapat melihat data unit ini")
				return
			}
			next(huma.WithContext(ctx, tenancy.With(ctx.Context(), scope)))
		}
	}
}

// serveHTTP starts the HTTP server with the application and drains it on stop.
func serveHTTP(lc fx.Lifecycle, h http.Handler, cfg config.Config, log *slog.Logger) {
	srv := server.New(fmt.Sprintf(":%d", cfg.Port), "api", h)
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := guardRole(ctx, cfg, log); err != nil {
				return err
			}
			return server.Start(ctx, srv, log)
		},
		OnStop: func(ctx context.Context) error { return server.Stop(ctx, srv, log) },
	})
}

// guardRole refuses to serve with a database role that escapes row-level
// security. Locally, where the database owner is the usual login, it warns.
func guardRole(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	err := db.CheckRole(ctx, cfg.DatabaseURL)
	if errors.Is(err, db.ErrUnsafeRole) && cfg.IsLocal() {
		log.WarnContext(ctx, "serving with a role that bypasses tenant isolation; allowed only with APP_ENV=local", "error", err)
		return nil
	}
	return err
}
