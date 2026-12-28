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
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/google/uuid"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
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
	Config    config.Config
	Log       *slog.Logger
	Routes    []Routes         `group:"routes"`
	Manifests []Manifest       `group:"manifests"`
	Guard     EntitlementGuard `optional:"true"`
	// APIMiddleware wraps every route under /api/, for example authentication.
	APIMiddleware []server.Middleware `group:"api_middleware"`
	// Resolver decides each tenant request's scope; the access module provides
	// it. The server does not start without one if any route is Tenant.
	Resolver  tenancy.Resolver  `optional:"true"`
	Directory tenancy.Directory `optional:"true"`
	// Families decides which child a guardian's request may see; access provides it.
	Families tenancy.FamilyResolver `optional:"true"`
	// Authorizer decides every operation's declared permission before its
	// handler runs, and Catalogue lists the permissions that exist; the access
	// module provides both. Without them, as in contract tests and document
	// generation, operations declared with Stub stay closed unless the test
	// supplies Contracts.Allow.
	Authorizer authz.Authorizer `optional:"true"`
	Catalogue  authz.Catalogue  `optional:"true"`
	// OnFirstUse builds each module's operations when its first request
	// arrives. Only tests set it (OnFirstUse): one process starts hundreds of
	// applications that each call a few modules. Serving builds and checks all.
	OnFirstUse bool `name:"on_first_use" optional:"true"`
}

// OnFirstUse makes a test's handler build only the modules it calls.
var OnFirstUse = fx.Supply(fx.Annotated{Name: "on_first_use", Target: true})

// NewHandler returns the root handler: /health and /version, then every
// module's operations under /api/v1/<module> behind the API middleware.
func NewHandler(in HandlerIn) (http.Handler, error) {
	if !in.Config.IsLocal() {
		if strings.TrimSpace(in.Config.ClerkSecretKey) == "" {
			return nil, errors.New("CLERK_SECRET_KEY is required outside local development")
		}
		if in.Directory == nil {
			return nil, errors.New("tenancy.Directory is required outside local development (add org)")
		}
	}
	if !in.Config.IsLocal() && in.Guard == nil {
		return nil, errors.New("an entitlement guard is required outside local development")
	}
	router := server.NewRouter(server.Options{
		Unit: "api", Version: in.Config.Version, Commit: Commit(), Timeout: in.Config.ReqTimeout,
		CORSOrigins: in.Config.CORSOrigins, Log: in.Log, APIMiddleware: in.APIMiddleware,
		TrustedProxy: in.Config.CloudRunService != "", BalancerIP: in.Config.CloudRunBalancerIP,
	})
	if in.Resolver == nil && slices.ContainsFunc(in.Routes, func(r Routes) bool { return r.Tenant || r.Foundation || r.Contracts != nil }) {
		return nil, errors.New("a module has tenant routes but no module provides tenancy.Resolver (add access)")
	}
	if (in.Authorizer == nil) != (in.Catalogue == nil) {
		return nil, errors.New("an authorizer needs a permission catalogue, and the other way round")
	}
	if in.OnFirstUse {
		for _, r := range in.Routes {
			build := sync.OnceValues(func() (http.Handler, error) {
				mux := http.NewServeMux()
				return mux, mountServing(mux, in, []Routes{r})
			})
			router.API().HandleFunc("/api/v1/"+r.Module+"/", func(w http.ResponseWriter, req *http.Request) {
				h, err := build()
				if err != nil {
					panic(err)
				}
				h.ServeHTTP(w, req)
			})
		}
		return router, nil
	}
	if err := mountServing(router.API(), in, in.Routes); err != nil {
		return nil, err
	}
	return router, nil
}

// mountServing adds routes to mux behind the serving middleware and refuses
// operations whose permission the catalogue does not allow.
func mountServing(mux *http.ServeMux, in HandlerIn, routes []Routes) error {
	api := humago.New(mux, humaConfig("Cendekia API", ""))
	if err := mountAll(api, routes, servingMiddleware(in, api)); err != nil {
		return err
	}
	if in.Catalogue == nil {
		return nil
	}
	return checkPermissions(api.OpenAPI(), in.Catalogue)
}

func servingMiddleware(in HandlerIn, api huma.API) *serving {
	mw := &serving{keys: EntitlementKeys(in.Manifests), tenant: tenant(in.Resolver, in.Log), foundation: foundation(in.Resolver, in.Log), child: child(in.Families, in.Log)}
	if in.Guard != nil {
		mw.entitle = func(grp *huma.Group, module string, unit bool) {
			if key := mw.keys[module]; key != "" {
				grp.UseMiddleware(entitled(api, in.Guard, key, unit, in.Log))
			}
		}
	}
	if in.Authorizer != nil {
		mw.permit = permit(in.Authorizer, in.Catalogue, in.Log, in.Config.Env == config.Local)
	}
	return mw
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
	cfg.Transformers = append(cfg.Transformers, logFailure)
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

// groupMiddleware wraps every operation of a route group.
type groupMiddleware func(api huma.API) func(huma.Context, func(huma.Context))

// serving holds the middleware of a serving API: tenant on tenant groups, then
// permit, when an authorizer is present, on every group.
type serving struct {
	keys                       map[string]string
	entitle                    func(*huma.Group, string, bool)
	tenant, foundation, permit groupMiddleware
	child                      groupMiddleware
}

// Foundation registrations receive their scope in registerGroup. Operations
// on a mixed global group must declare it individually.
func (mw *serving) scopedGroup(api huma.API, module string, unit, foundation bool) *huma.Group {
	kind := accountGroup
	if unit {
		kind = unitGroup
	}
	grp := moduleGroup(api, module, kind, mw)
	if mw != nil && mw.keys[module] != "" && !unit && !foundation {
		grp.UseSimpleModifier(requireEntitlementScope)
	}
	return grp
}

// groupKind says whom the operations of a route group act for.
type groupKind uint8

const (
	accountGroup groupKind = iota // an account, the console or a foundation
	unitGroup                     // one unit, for its staff
	childGroup                    // one child, for a guardian
)

// moduleGroup is one module's route group: unit groups document X-Unit-ID
// and, when serving, resolve the tenant; every serving group checks the
// permission when an authorizer is present.
func moduleGroup(api huma.API, module string, kind groupKind, mw *serving) *huma.Group {
	var grp *huma.Group
	if mw != nil {
		grp = huma.NewGroup(api, "/api/v1/"+module)
		grp.UseMiddleware(checkSession(api))
	} else {
		grp = huma.NewGroup(api)
	}
	grp.UseSimpleModifier(func(o *huma.Operation) {
		documentFlags(o)
		if !hasFlag(o, Public) {
			o.Security = []map[string][]string{{"clerk": {}}}
		}
	})
	switch kind {
	case unitGroup:
		grp.UseSimpleModifier(rejectPublic)
		grp.UseSimpleModifier(documentTenant)
		if mw != nil {
			grp.UseMiddleware(mw.tenant(api))
		}
	case childGroup:
		grp.UseSimpleModifier(rejectPublic)
		grp.UseSimpleModifier(documentChild)
		if mw != nil {
			grp.UseMiddleware(mw.child(api))
		}
	case accountGroup:
		if mw != nil {
			grp.UseMiddleware(mw.foundation(api))
		}
	}
	if mw != nil && mw.permit != nil {
		grp.UseMiddleware(mw.permit(api))
	}
	if mw != nil && mw.entitle != nil {
		mw.entitle(grp, module, kind != accountGroup)
	}
	return grp
}

// mountAll adds every module's operations to api, sorted by module name so the
// generated documents are stable. When serving, paths get /api/v1/<module>,
// tenant groups get mw.tenant and every group gets mw.permit; a document needs
// none of them (mw is nil).
func mountAll(api huma.API, routes []Routes, mw *serving) error {
	routes = slices.Clone(routes)
	slices.SortFunc(routes, func(a, b Routes) int { return strings.Compare(a.Module, b.Module) })
	// Write conventions cover the document up to the last participating module.
	// Later modules keep their own response descriptions.
	lastWithConventions := -1
	for i, r := range routes {
		if r.WriteConventions {
			lastWithConventions = i
		}
	}
	for i, r := range routes {
		if r.Module == "" || (r.Register == nil && r.Contracts == nil) {
			return fmt.Errorf("routes %d: module and route registration are required", i)
		}
		if i > 0 && routes[i-1].Module == r.Module {
			return fmt.Errorf("routes: module %q registered twice", r.Module)
		}
		group := func(unit, foundation bool) *huma.Group { return mw.scopedGroup(api, r.Module, unit, foundation) }
		if r.Register != nil {
			if err := registerGroup(group(r.Tenant, r.Foundation), r); err != nil {
				return err
			}
		}
		if r.Contracts != nil {
			c := Contracts{Global: group(false, false), Unit: group(true, false), Child: moduleGroup(api, r.Module, childGroup, mw)}
			if mw != nil && mw.permit != nil {
				// permit has already decided the operation's permission; a
				// nil Allow would keep every stub closed.
				c.Allow = func(huma.Context, string) bool { return true }
			}
			r.Contracts(c)
		}
		if i == lastWithConventions {
			server.DocumentConventions(api.OpenAPI())
		}
	}
	return nil
}

func registerGroup(g *huma.Group, r Routes) error {
	if r.Tenant && r.Foundation {
		return fmt.Errorf("routes: %s declares two scopes", r.Module)
	}
	if r.Foundation {
		g.UseSimpleModifier(documentFoundation)
	}
	r.Register(g)
	return nil
}

func documentFoundation(o *huma.Operation) {
	rejectPublic(o)
	if o.Method != http.MethodGet {
		panic(o.OperationID + ": foundation operations must be GET")
	}
	if o.Extensions == nil {
		o.Extensions = map[string]any{}
	}
	o.Extensions["x-scope"] = "foundation"
	if !slices.ContainsFunc(o.Parameters, func(p *huma.Param) bool { return p.Name == tenancy.FoundationHeader && p.In == "header" }) {
		o.Parameters = append(o.Parameters, &huma.Param{Name: tenancy.FoundationHeader, In: "header", Required: true, Schema: &huma.Schema{Type: "string", Format: "uuid", MaxLength: new(36)}})
	}
}

// rejectPublic stops the server from starting when a unit group registers a
// public operation: tenant would answer 401 to every unsigned request, so the
// operation could never be public. It covers raw registrations as well as
// Handle, which rejects the same mistake before it registers.
func rejectPublic(o *huma.Operation) {
	if hasFlag(o, Public) {
		panic(o.OperationID + ": a public operation cannot act on a unit")
	}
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
func tenant(r tenancy.Resolver, log *slog.Logger) groupMiddleware {
	return func(api huma.API) func(huma.Context, func(huma.Context)) {
		return func(ctx huma.Context, next func(huma.Context)) {
			// A missing session comes first: an unsigned request is 401
			// whether or not it names a unit.
			subject, ok := tenancy.SubjectFrom(ctx.Context())
			if !ok {
				_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Silakan masuk terlebih dahulu")
				return
			}
			if _, parseErr := value.ParseID(ctx.Header(tenancy.Header)); tenancy.IsConsoleIdentity(ctx.Context()) && parseErr != nil {
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "", &ProblemDetails{Status: 403, Title: "Anda tidak memiliki akses ke unit ini", Type: "https://cendekia.app/problems/no-membership"})
				return
			}
			unit, err := value.ParseID(ctx.Header(tenancy.Header))
			if err != nil {
				_ = huma.WriteErr(api, ctx, http.StatusBadRequest, "Unit belum dipilih")
				return
			}
			rctx := ctx.Context()
			if ctx.Method() != http.MethodGet && ctx.Method() != http.MethodHead {
				rctx = tenancy.WithFresh(rctx) // a removed member never writes, even within the cache TTL
			}
			scope, err := r.Resolve(rctx, subject, unit)
			if err == nil && tenancy.IsConsoleIdentity(rctx) && (scope.Support == "" || scope.SupportGrantID == (value.ID{})) {
				err = tenancy.ErrForbidden
			}
			switch {
			case errors.Is(err, tenancy.ErrForbidden):
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "", &ProblemDetails{Status: 403, Title: "Anda tidak memiliki akses ke unit ini", Type: "https://cendekia.app/problems/no-membership"})
				return
			case err != nil:
				log.ErrorContext(ctx.Context(), "resolve tenancy scope", "error_type", fmt.Sprintf("%T", err))
				_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar")
				return
			case !scope.Write && writesData(ctx.Method(), ctx.Operation()):
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "Anda hanya dapat melihat data unit ini")
				return
			}
			next(huma.WithContext(ctx, tenancy.With(ctx.Context(), scope)))
		}
	}
}

// permit refuses a request whose caller does not hold the permission the
// operation declares, before the handler runs (spec 0005 FR-003). It runs after
// tenant, so on a unit route the authorizer sees the caller's scope. A decision
// that could not be made is answered 503, never as allowed.
func permit(az authz.Authorizer, cat authz.Catalogue, log *slog.Logger, localDev bool) groupMiddleware {
	return func(api huma.API) func(huma.Context, func(huma.Context)) {
		return func(ctx huma.Context, next func(huma.Context)) {
			permission, _ := ctx.Operation().Metadata["permission"].(string)
			subject, ok := tenancy.SubjectFrom(ctx.Context())
			if !ok && !hasFlag(ctx.Operation(), Public) && !allowsUnlinked(ctx) {
				_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Silakan masuk terlebih dahulu")
				return
			}
			if permission == "" { // checkPermissions refuses to start with one; refuse anyway
				writeForbidden(api, ctx)
				return
			}
			// Console requests never select a tenant through headers.
			if isConsolePath(ctx.Operation().Path) && (ctx.Header(tenancy.Header) != "" || ctx.Header(tenancy.FoundationHeader) != "") {
				writeForbidden(api, ctx)
				return
			}
			if isConsolePath(ctx.Operation().Path) && !consoleCaller(ctx.Context(), cat, permission, subject, localDev) {
				writeForbidden(api, ctx)
				return
			}
			role, err := authorizedRole(az, ctx.Context(), permission)
			// A shared job URL serves two kinds. The handler verifies the permission for the actual kind.
			if errors.Is(err, authz.ErrForbidden) && ctx.Operation().OperationID == "getImporterJob" && permission == "importer.import.read" {
				role, err = authorizedRole(az, ctx.Context(), "importer.export.read")
			}
			switch {
			case errors.Is(err, authz.ErrForbidden):
				writeForbidden(api, ctx)
				return
			case err != nil:
				log.ErrorContext(ctx.Context(), "authorize", "permission", permission, "error_type", fmt.Sprintf("%T", err))
				_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar")
				return
			}
			next(actingAs(ctx, subject, role))
		}
	}
}

// actingAs names the role that allowed the request, so the audit trail can record it.
func actingAs(ctx huma.Context, subject, role string) huma.Context {
	if role == "" {
		return ctx
	}
	actor, _ := tenancy.ActorFrom(ctx.Context())
	actor.Kind, actor.Subject, actor.Role = tenancy.ActorUser, subject, role
	return huma.WithContext(ctx, tenancy.WithActor(ctx.Context(), actor))
}

func authorizedRole(az authz.Authorizer, ctx context.Context, permission string) (string, error) {
	if a, ok := az.(interface {
		AuthorizeRole(context.Context, string) (string, error)
	}); ok {
		return a.AuthorizeRole(ctx, permission)
	}
	return "", az.Authorize(ctx, permission)
}

// consoleCaller reports whether the authorizer may decide a console route for
// this caller. Tenant grants cannot authorize a shared console permission;
// verified console identities are then checked against CellConsole and
// console_member.
func consoleCaller(ctx context.Context, cat authz.Catalogue, permission, subject string, localDev bool) bool {
	return cat.ConsoleOnly(permission) ||
		(tenancy.IsConsoleIdentity(ctx) && cat.ConsoleGrant(permission)) ||
		(localDev && subject == tenancy.LocalSubject)
}

// checkPermissions refuses to serve when an operation declares no permission,
// one the catalogue does not know, or a console-only permission outside a
// /console route (spec 0005 FR-002). It lists every offender at once.
func checkPermissions(doc *huma.OpenAPI, cat authz.Catalogue) error {
	var problems []string
	for path, item := range doc.Paths {
		for _, op := range []*huma.Operation{item.Get, item.Put, item.Post, item.Delete, item.Options, item.Head, item.Patch, item.Trace} {
			if op == nil {
				continue
			}
			permission, _ := op.Metadata["permission"].(string)
			switch {
			case permission == "":
				problems = append(problems, op.OperationID+": declares no permission")
			case !cat.Declared(permission):
				problems = append(problems, op.OperationID+": unknown permission "+permission)
			case cat.ConsoleOnly(permission) && !isConsolePath(path):
				problems = append(problems, op.OperationID+": console permission "+permission+" outside /console")
			}
		}
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return fmt.Errorf("operation permissions (spec 0005 FR-002):\n  %s", strings.Join(problems, "\n  "))
}

// isConsolePath reports whether a served path (/api/v1/<module>/...) is a
// console route.
func isConsolePath(path string) bool {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	return len(parts) > 3 && parts[3] == "console"
}

// serveHTTP starts the HTTP server with the application and drains it on stop.
func serveHTTP(lc fx.Lifecycle, h http.Handler, cfg config.Config, log *slog.Logger) {
	if !cfg.IsLocal() && cfg.RelayURL != "" {
		next := h
		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, finish := db.DeferRelay(r.Context())
			defer finish()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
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
		log.WarnContext(ctx, "serving with a role that bypasses tenant isolation; allowed only with APP_ENV=local", "error_type", fmt.Sprintf("%T", err))
		return nil
	}
	return err
}

func foundation(r tenancy.Resolver, log *slog.Logger) groupMiddleware {
	return func(api huma.API) func(huma.Context, func(huma.Context)) {
		return func(ctx huma.Context, next func(huma.Context)) {
			if ctx.Operation().Extensions["x-scope"] != "foundation" {
				next(ctx)
				return
			}
			subject, ok := tenancy.SubjectFrom(ctx.Context())
			if !ok {
				_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Silakan masuk terlebih dahulu")
				return
			}
			f, err := value.ParseID(ctx.Header(tenancy.FoundationHeader))
			if err != nil {
				_ = huma.WriteErr(api, ctx, http.StatusBadRequest, "Yayasan belum dipilih")
				return
			}
			s, err := r.ResolveFoundation(ctx.Context(), subject, f)
			switch {
			case err != nil && !errors.Is(err, tenancy.ErrForbidden):
				log.ErrorContext(ctx.Context(), "resolve foundation", "error_type", fmt.Sprintf("%T", err))
				_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar")
			case err != nil || s.Write || s.Unit != (value.ID{}) || s.Subject != subject || s.Foundation != f || len(s.Units) == 0:
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "", &ProblemDetails{Status: http.StatusForbidden, Title: "Anda tidak memiliki akses ke yayasan ini", Type: "https://cendekia.app/problems/no-membership"})
			default:
				next(huma.WithContext(ctx, tenancy.With(ctx.Context(), s)))
			}
		}
	}
}
