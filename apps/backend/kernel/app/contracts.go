package app

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// Flags a module may set in an operation's Metadata before Handle or Stub.
const (
	// Public marks an operation that needs no session: its document gets no
	// Clerk security (the module may declare its own scheme, as
	// inspectInvitation does with its token header), the kernel lets it
	// through without a subject, and it must declare a permission every
	// caller holds (spec 0003).
	Public = "public"
	// AllowUnlinked marks an operation a signed-in Clerk user may call before
	// their Cendekia account exists (spec 0003 FR-014).
	AllowUnlinked = "allowUnlinked"
	// BodyRead identifies a unit read whose sensitive filter belongs in a POST body.
	BodyRead = "bodyRead"
)

// ChildScope registers an operation for guardians: it takes X-Child-ID and sees that child only.
const ChildScope = "child"

// flagExtensions names the OpenAPI extension that documents each flag.
var flagExtensions = []struct{ name, ext string }{{Public, "x-public"}, {AllowUnlinked, "x-allow-unlinked"}, {BodyRead, "x-body-read"}}

// documentFlags adds the extension of every flag an operation sets, so an
// operation registered with huma directly is documented as Handle documents it.
func documentFlags(o *huma.Operation) {
	for _, f := range flagExtensions {
		if !hasFlag(o, f.name) {
			continue
		}
		if o.Extensions == nil {
			o.Extensions = map[string]any{}
		}
		o.Extensions[f.ext] = true
	}
}

// hasFlag reports whether op sets the Metadata flag name.
func hasFlag(op *huma.Operation, name string) bool {
	v, _ := op.Metadata[name].(bool)
	return v
}

// writesData defaults to a write unless a protected unit lookup explicitly
// declares both a read permission and a body-only filter.
func writesData(method string, op *huma.Operation) bool {
	if method == http.MethodGet || method == http.MethodHead {
		return false
	}
	if method != http.MethodPost || op == nil || !hasFlag(op, BodyRead) {
		return true
	}
	permission, _ := op.Metadata["permission"].(string)
	return op.Extensions["x-scope"] != "unit" || hasFlag(op, Public) || !strings.HasSuffix(permission, ".read")
}

// Contracts shares the module prefix and document across both route groups.
// Allow is absent on the running server. Contract tests supply a scoped fake.
type Contracts struct {
	Global, Unit huma.API
	// Child holds the operations of guardians, each about one child (ADR 0021).
	Child huma.API
	Allow func(huma.Context, string) bool
}

func (c Contracts) group(scope string) huma.API {
	switch scope {
	case "unit":
		return c.Unit
	case ChildScope:
		return c.Child
	default:
		return c.Global
	}
}

// Stub documents the final success type but never reads or writes data.
func Stub[I, O any](c Contracts, scope, permission string, op huma.Operation) {
	Handle(c, scope, permission, op, func(context.Context, *I) (*O, error) {
		return nil, &ProblemDetails{Type: "https://cendekia.app/problems/not-implemented", Title: "Fitur ini belum tersedia", Status: http.StatusNotImplemented}
	})
}

// Handle registers an operation of a module's contract with its handler. It
// declares the operation exactly as Stub does, so a use case replaces a stub
// by swapping the call and keeps the document unchanged.
func Handle[I, O any](c Contracts, scope, permission string, op huma.Operation, handler func(context.Context, *I) (*O, error)) {
	if scope == "foundation" && (op.Method != http.MethodGet || hasFlag(&op, Public)) {
		panic(op.OperationID + ": a foundation operation must be a protected GET")
	}
	api := c.group(scope)
	if api == nil { // a test that serves only the staff side of a module
		return
	}
	public := hasFlag(&op, Public)
	if public && api != c.Global {
		panic(op.OperationID + ": a public operation cannot act on a unit")
	}
	if len(op.Tags) == 0 {
		tag, _, _ := strings.Cut(permission, ".")
		op.Tags = []string{tag}
	}
	metadata := map[string]any{"permission": permission}
	op.Extensions = map[string]any{"x-permission": permission, "x-scope": scope}
	for _, f := range flagExtensions {
		if hasFlag(&op, f.name) {
			metadata[f.name], op.Extensions[f.ext] = true, true
		}
	}
	op.Metadata = metadata
	op.Errors = append(op.Errors, 400, 401, 403, 404, 422, 429, 501, 503)
	DocumentVersionConflict(api, &op)
	op.Middlewares = huma.Middlewares{func(ctx huma.Context, next func(huma.Context)) {
		if _, ok := tenancy.SubjectFrom(ctx.Context()); !ok && !public && !allowsUnlinked(ctx) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Silakan masuk terlebih dahulu")
			return
		}
		if c.Allow == nil || !c.Allow(ctx, permission) {
			writeForbidden(api, ctx)
			return
		}
		next(ctx)
	}}
	huma.Register(api, op, handler)
}

// Distinguish a permission refusal from a missing membership or failed readiness check.
func writeForbidden(api huma.API, ctx huma.Context) {
	const title = "Anda tidak punya akses"
	_ = huma.WriteErr(api, ctx, http.StatusForbidden, title, &ProblemDetails{Type: "https://cendekia.app/problems/forbidden", Status: http.StatusForbidden, Title: title})
}
