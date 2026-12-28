package contracts

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
)

const (
	testAccount    = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"
	testGrant      = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a73"
	testFoundation = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a60"
)

// accessRouter serves the access module's routes with the test memberships.
// grant stands in for the authorizer; nil keeps every stub closed, as on the
// running server until ST-04.1 wires the real one.
func accessRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	return moduleRouter(t, access.Module, grant)
}

// moduleRouter serves one module's routes with the test memberships and
// grant in place of the authorizer.
func moduleRouter(t *testing.T, module fx.Option, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	routes := moduleRoutes(t, module)
	for i, r := range routes.All {
		if r.Contracts != nil && grant != nil {
			orig := r.Contracts
			routes.All[i].Contracts = func(c app.Contracts) { c.Allow = grant; orig(c) }
		}
	}
	h, err := app.NewHandler(app.HandlerIn{
		Log:      slog.New(slog.DiscardHandler),
		Routes:   routes.All,
		Resolver: testMemberships{},
		Config:   config.Config{Env: config.Local, ReqTimeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// allowAccess grants a permission the way spec 0005's matrix places it: unit
// operations to the treasurer subject in the test unit (the stand-in for an
// operator), console operations to the console subject.
func allowAccess(ctx huma.Context, _ string) bool {
	subject, _ := tenancy.SubjectFrom(ctx.Context())
	switch ctx.Operation().Extensions["x-scope"] {
	case "console":
		return subject == "console"
	case "unit":
		scope, ok := tenancy.From(ctx.Context())
		return ok && scope.Unit.String() == testUnit && subject == "treasurer"
	default:
		return subject != ""
	}
}

type accessCall struct {
	op, method, path, unit, body, permission string
	// module is the URL segment; empty means access.
	module  string
	headers map[string]string
	// served is true once the operation's use case replaces its stub.
	served bool
}

func (c accessCall) do(t *testing.T, h http.Handler, subject string) *httptest.ResponseRecorder {
	t.Helper()
	ctx := t.Context()
	if subject != "" {
		ctx = tenancy.WithSubject(ctx, subject)
	}
	module := c.module
	if module == "" {
		module = "access"
	}
	req := httptest.NewRequestWithContext(ctx, c.method, "/api/v1/"+module+"/"+c.path, strings.NewReader(c.body))
	if c.body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.unit != "" {
		req.Header.Set(tenancy.Header, c.unit)
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

var (
	idem    = map[string]string{"Idempotency-Key": "form-1"}
	ifMatch = map[string]string{"If-Match": `"1"`}
)

// accessCalls is one valid request for every operation of spec 0005.
var accessCalls = []accessCall{
	{op: "getMyAccess", method: http.MethodGet, path: "me/access", unit: testUnit, permission: "access.me.read"},
	{op: "listMyChildren", method: http.MethodGet, path: "my-children", permission: "access.mobile_child.read", served: true},
	{op: "listRoles", method: http.MethodGet, path: "roles", permission: "access.role.read", served: true},
	{op: "listMemberships", method: http.MethodGet, path: "memberships?role=teller&status=revoked&limit=20", unit: testUnit, permission: "access.membership.read"},
	{op: "getMembership", method: http.MethodGet, path: "memberships/" + testAccount, unit: testUnit, permission: "access.membership.read"},
	{
		op: "createMembership", method: http.MethodPost, path: "memberships", unit: testUnit, permission: "access.membership.create",
		body: `{"accountId":"` + testAccount + `","roles":["teller","homeroom_teacher"]}`, headers: idem,
	},
	{
		op: "updateMembership", method: http.MethodPatch, path: "memberships/" + testAccount, unit: testUnit, permission: "access.membership.update",
		body: `{"roles":["treasurer"]}`, headers: ifMatch,
	},
	{op: "revokeMembership", method: http.MethodPost, path: "memberships/" + testAccount + "/revoke", unit: testUnit, permission: "access.membership.revoke", headers: ifMatch},
	{op: "listSupportGrants", method: http.MethodGet, path: "support-grants", unit: testUnit, permission: "access.support_grant.read"},
	{
		op: "createSupportGrant", method: http.MethodPost, path: "support-grants", unit: testUnit, permission: "access.support_grant.create",
		body: `{"access":"read","hours":24,"reason":"Memeriksa laporan setoran"}`, headers: idem,
	},
	{op: "revokeSupportGrant", method: http.MethodPost, path: "support-grants/" + testGrant + "/revoke", unit: testUnit, permission: "access.support_grant.revoke"},
	{op: "getUnitOnboarding", method: http.MethodGet, path: "console/units/" + testUnit + "/onboarding", permission: "access.onboarding.read"},
	{
		op: "createOnboardingGrant", method: http.MethodPost, path: "console/units/" + testUnit + "/onboarding-grants", permission: "access.onboarding_grant.create",
		body: `{"days":7,"reason":"Menyiapkan data awal unit baru"}`, headers: idem,
	},
	{op: "listBoardMembers", method: http.MethodGet, path: "console/foundations/" + testFoundation + "/board-members", permission: "access.board_member.read"},
	{op: "revokeBoardMember", method: http.MethodPost, path: "console/foundations/" + testFoundation + "/board-members/" + testAccount + "/revoke", permission: "access.board_member.revoke"},
}

func subjectFor(c accessCall) string {
	if strings.HasPrefix(c.path, "console/") {
		return "console"
	}
	return "treasurer"
}

func TestAccessContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	closed := accessRouter(t, nil)
	doc := accessDoc(t)
	for _, c := range accessCalls {
		t.Run(c.op, func(t *testing.T) {
			t.Parallel()
			if w := c.do(t, closed, subjectFor(c)); w.Code != http.StatusForbidden {
				t.Fatalf("without authorizer: got %d, want 403: %s", w.Code, w.Body.String())
			}
			var asked []string
			h := accessRouter(t, func(ctx huma.Context, p string) bool {
				asked = append(asked, p)
				return allowAccess(ctx, p)
			})
			w := c.do(t, h, subjectFor(c))
			if c.served {
				if w.Code != http.StatusOK {
					t.Fatalf("served operation: got %d, want 200: %s", w.Code, w.Body.String())
				}
			} else if problem := (app.ProblemDetails{}); w.Code != http.StatusNotImplemented ||
				!strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") ||
				json.Unmarshal(w.Body.Bytes(), &problem) != nil ||
				problem.Status != http.StatusNotImplemented ||
				problem.Type != "https://cendekia.app/problems/not-implemented" ||
				problem.Title != "Fitur ini belum tersedia" {
				t.Fatalf("expected 501 RFC 9457 problem, got %d %v %s", w.Code, w.Header(), w.Body.String())
			}
			validateResponse(t, doc, c.op, w)
			if len(asked) != 1 || asked[0] != c.permission {
				t.Fatalf("authorizer asked %v, want exactly [%s]", asked, c.permission)
			}
		})
	}
}

func TestAccessContractsDeclareEveryOperation(t *testing.T) {
	t.Parallel()
	got := map[string]string{}
	for id, op := range accessOperations(accessDoc(t)) {
		got[id], _ = op.Metadata["permission"].(string)
	}
	if len(got) != len(accessCalls) {
		t.Fatalf("access registers %d operations, the spec lists %d: %v", len(got), len(accessCalls), got)
	}
	for _, c := range accessCalls {
		if got[c.op] != c.permission {
			t.Errorf("%s declares permission %q, want %q", c.op, got[c.op], c.permission)
		}
	}
}

// accessDoc is the access module's declared contract.
func accessDoc(t *testing.T) huma.API {
	t.Helper()
	return moduleDoc(t, access.Module, access.Name)
}

// moduleRoutes builds module the way the server does and returns its routes.
func moduleRoutes(t *testing.T, module fx.Option) app.RoutesIn {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger,
		fx.Supply(config.Config{DatabaseURL: "postgres://unused:unused@127.0.0.1:1/unused", DBMaxConns: 1}),
		fx.Provide(func() value.Clock { return value.SystemClock{} }, func() context.Context { return t.Context() }),
		module, fx.Populate(&routes))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.WithoutCancel(t.Context())) })
	return routes
}

// moduleDoc registers module's operations on a bare API, so a test can read
// the contract the module declares.
func moduleDoc(t *testing.T, module fx.Option, name string) huma.API {
	t.Helper()
	routes := moduleRoutes(t, module)
	cfg := huma.DefaultConfig("t", "0")
	cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
	doc := humago.New(http.NewServeMux(), cfg)
	for _, r := range routes.All {
		if r.Module == name && r.Contracts != nil {
			r.Contracts(app.Contracts{Global: doc, Unit: doc})
		}
	}
	return doc
}

func accessOperations(doc huma.API) map[string]*huma.Operation {
	ops := map[string]*huma.Operation{}
	for _, item := range doc.OpenAPI().Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Patch} {
			if op != nil {
				ops[op.OperationID] = op
			}
		}
	}
	return ops
}

// validateResponse checks a response body against the schema the operation
// declares for its status and media type.
func validateResponse(t *testing.T, doc huma.API, opID string, w *httptest.ResponseRecorder) {
	t.Helper()
	op := accessOperations(doc)[opID]
	if op == nil {
		t.Fatalf("%s is not declared", opID)
	}
	resp := op.Responses[strconv.Itoa(w.Code)]
	if resp == nil {
		t.Fatalf("%s declares no %d response", opID, w.Code)
	}
	mediaType, _, _ := strings.Cut(w.Header().Get("Content-Type"), ";")
	content := resp.Content[mediaType]
	if content == nil || content.Schema == nil {
		t.Fatalf("%s declares no %s body for %d", opID, mediaType, w.Code)
	}
	var body any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	res := &huma.ValidateResult{}
	huma.Validate(doc.OpenAPI().Components.Schemas, content.Schema, huma.NewPathBuffer([]byte{}, 0), huma.ModeReadFromServer, body, res)
	if len(res.Errors) > 0 {
		t.Fatalf("%s %d body breaks its schema: %v: %s", opID, w.Code, res.Errors, w.Body.String())
	}
}

func TestAccessScopeAndValidation(t *testing.T) {
	t.Parallel()
	h := accessRouter(t, allowAccess)
	member := "memberships/" + testAccount
	for _, tc := range []struct {
		name    string
		call    accessCall
		subject string
		want    int
	}{
		{"largest version", accessCall{method: http.MethodPost, path: member + "/revoke", unit: testUnit, headers: map[string]string{"If-Match": `"2147483647"`}}, "treasurer", http.StatusNotImplemented},
		{"version above int4", accessCall{method: http.MethodPost, path: member + "/revoke", unit: testUnit, headers: map[string]string{"If-Match": `"2147483648"`}}, "treasurer", http.StatusUnprocessableEntity},
		{"unauthenticated", accessCall{method: http.MethodGet, path: "me/access", unit: testUnit}, "", http.StatusUnauthorized},
		{"unauthenticated without a unit header", accessCall{method: http.MethodGet, path: "memberships"}, "", http.StatusUnauthorized},
		{"missing unit header", accessCall{method: http.MethodGet, path: "memberships"}, "treasurer", http.StatusBadRequest},
		{"school role on console route", accessCall{method: http.MethodGet, path: "console/foundations/" + testFoundation + "/board-members"}, "treasurer", http.StatusForbidden},
		{"board role is never grantable", accessCall{method: http.MethodPost, path: "memberships", unit: testUnit, body: `{"accountId":"` + testAccount + `","roles":["foundation_board"]}`, headers: idem}, "treasurer", http.StatusUnprocessableEntity},
		{"duplicate roles", accessCall{method: http.MethodPost, path: "memberships", unit: testUnit, body: `{"accountId":"` + testAccount + `","roles":["teller","teller"]}`, headers: idem}, "treasurer", http.StatusUnprocessableEntity},
		{"no roles", accessCall{method: http.MethodPatch, path: member, unit: testUnit, body: `{"roles":[]}`, headers: ifMatch}, "treasurer", http.StatusUnprocessableEntity},
		{"missing idempotency key", accessCall{method: http.MethodPost, path: "memberships", unit: testUnit, body: `{"accountId":"` + testAccount + `","roles":["teller"]}`}, "treasurer", http.StatusUnprocessableEntity},
		{"missing If-Match", accessCall{method: http.MethodPost, path: member + "/revoke", unit: testUnit}, "treasurer", http.StatusPreconditionRequired},
		{"malformed If-Match", accessCall{method: http.MethodPost, path: member + "/revoke", unit: testUnit, headers: map[string]string{"If-Match": "1"}}, "treasurer", http.StatusUnprocessableEntity},
		{"support grant over 72 hours", accessCall{method: http.MethodPost, path: "support-grants", unit: testUnit, body: `{"access":"read","hours":73,"reason":"Memeriksa laporan"}`, headers: idem}, "treasurer", http.StatusUnprocessableEntity},
		{"support reason with control character", accessCall{method: http.MethodPost, path: "support-grants", unit: testUnit, body: `{"access":"write","hours":2,"reason":"baris\nbaru"}`, headers: idem}, "treasurer", http.StatusUnprocessableEntity},
		{"onboarding grant over 14 days", accessCall{method: http.MethodPost, path: "console/units/" + testUnit + "/onboarding-grants", body: `{"days":15,"reason":"Menyiapkan unit"}`, headers: idem}, "console", http.StatusUnprocessableEntity},
		{"unknown status filter", accessCall{method: http.MethodGet, path: "memberships?status=deleted", unit: testUnit}, "treasurer", http.StatusUnprocessableEntity},
		{"limit above max", accessCall{method: http.MethodGet, path: "support-grants?limit=201", unit: testUnit}, "treasurer", http.StatusUnprocessableEntity},
		{"invalid account id", accessCall{method: http.MethodGet, path: "memberships/not-a-uuid", unit: testUnit}, "treasurer", http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if w := tc.call.do(t, h, tc.subject); w.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

// TestAccessUnitScopeRefusesFirst shows that the unit scope, not the
// permission check, refuses a forged unit and a read-only member's write:
// the permission hook allows everything and is never reached.
func TestAccessUnitScopeRefusesFirst(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		call    accessCall
		subject string
	}{
		{"forged unit header", accessCall{method: http.MethodGet, path: "memberships", unit: otherTestUnit}, "treasurer"},
		{"read-only member writes", accessCall{method: http.MethodPost, path: "memberships", unit: testUnit, body: `{"accountId":"` + testAccount + `","roles":["teller"]}`, headers: idem}, "board"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var asked atomic.Int32
			h := accessRouter(t, func(huma.Context, string) bool { asked.Add(1); return true })
			if w := tc.call.do(t, h, tc.subject); w.Code != http.StatusForbidden {
				t.Fatalf("got %d, want 403: %s", w.Code, w.Body.String())
			}
			if n := asked.Load(); n != 0 {
				t.Fatalf("permission hook ran %d times, want 0", n)
			}
		})
	}
}

func TestAccessMissingVersionIsPreconditionRequired(t *testing.T) {
	t.Parallel()
	h := accessRouter(t, allowAccess)
	doc := accessDoc(t)
	member := "memberships/" + testAccount
	for _, c := range []accessCall{
		{op: "updateMembership", method: http.MethodPatch, path: member, unit: testUnit, body: `{"roles":["treasurer"]}`},
		{op: "revokeMembership", method: http.MethodPost, path: member + "/revoke", unit: testUnit},
	} {
		t.Run(c.op, func(t *testing.T) {
			t.Parallel()
			w := c.do(t, h, "treasurer")
			var problem app.ProblemDetails
			if w.Code != http.StatusPreconditionRequired ||
				json.Unmarshal(w.Body.Bytes(), &problem) != nil ||
				problem.Type != "https://cendekia.app/problems/precondition-required" ||
				problem.Title != "Versi data diperlukan" ||
				problem.Status != http.StatusPreconditionRequired {
				t.Fatalf("expected 428 precondition-required, got %d %s", w.Code, w.Body.String())
			}
			validateResponse(t, doc, c.op, w)
		})
	}
}
