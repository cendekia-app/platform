// Package contracts exercises real HTTP registrations without a database.
package contracts

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

const (
	unit       = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"
	foundation = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70"
)

type memberships struct{}

func (memberships) Resolve(_ context.Context, subject string, id value.ID) (tenancy.Scope, error) {
	if (subject != "operator" && subject != "board" && subject != "homeroom_teacher") || id.String() != unit {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	return tenancy.Scope{Subject: subject, Unit: id, Write: subject == "operator" || subject == "homeroom_teacher"}, nil
}

// Only these synthetic roles and scopes authorize contract probes.
func allow(ctx huma.Context, permission string) bool {
	subject, _ := tenancy.SubjectFrom(ctx.Context())
	switch ctx.Operation().Extensions["x-scope"] {
	case "account":
		return subject == "operator" && permission == "org.me.read"
	case "foundation":
		return subject == "board" && ctx.Header("X-Foundation-ID") == foundation && permission == "org.foundation_unit.read"
	case "console":
		return subject == "console"
	case "unit":
		scope, ok := tenancy.From(ctx.Context())
		return ok && scope.Unit.String() == unit && subject == "operator"
	}
	return false
}

func router(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger, fx.Supply(config.Config{DatabaseURL: "postgres://localhost/unused", DBMaxConns: 1}), fx.Provide(func() value.Clock { return value.FixedClock{} }, func() context.Context { return t.Context() }), org.Module, document.Module, fx.Populate(&routes))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	if grant != nil {
		for i, r := range routes.All {
			routes.All[i].Contracts = func(c app.Contracts) { c.Allow = grant; r.Contracts(c) }
		}
	}
	h, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: routes.All, Resolver: memberships{}, Config: config.Config{Env: config.Local, ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func call(t *testing.T, h http.Handler, subject, method, path, body, unitID, foundationID string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(tenancy.WithSubject(t.Context(), subject), method, "/api/v1/"+path, strings.NewReader(body))
	if unitID != "" {
		req.Header.Set(tenancy.Header, unitID)
	}
	if foundationID != "" {
		req.Header.Set("X-Foundation-ID", foundationID)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if strings.HasSuffix(path, "/letterhead") {
		req.Header.Set("Accept", "application/pdf")
	}
	if method == "PATCH" || strings.HasSuffix(path, "/move") || strings.HasSuffix(path, "/cancel") ||
		strings.HasSuffix(path, "/exclusions") || strings.HasSuffix(path, "/commit") {
		req.Header.Set("If-Match", `"1"`)
	}
	if method == "POST" {
		req.Header.Set("Idempotency-Key", "synthetic")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestContracts(t *testing.T) {
	const (
		name   = `{"name":"Contoh"}`
		target = `{"institutionId":"` + unit + `"}`
		filter = "?foundationId=" + foundation
	)
	closed := router(t, nil)
	for _, tc := range []struct{ subject, method, path, permission, body string }{
		{"operator", "GET", "org/me/units", "org.me.read", ""},
		{"operator", "GET", "org/unit", "org.unit.read", ""},
		{"operator", "PATCH", "org/unit", "org.unit.update", `{"phone":null}`},
		{"operator", "GET", "org/unit/letterhead", "org.unit.read", ""},
		{"operator", "GET", "org/officials", "org.official.read", ""},
		{"operator", "POST", "org/officials", "org.official.create", `{"position":"principal","name":"Contoh","effectiveFrom":"2027-01-01"}`},
		{"operator", "PATCH", "org/officials/" + unit, "org.official.update", name},
		{"operator", "POST", "org/officials/" + unit + "/cancel", "org.official.cancel", ""},
		// listFoundationUnits is exercised against Postgres in TestFoundationScope.
		{"console", "GET", "org/console/foundations?q=AB", "org.foundation.read", ""},
		{"console", "POST", "org/console/foundations", "org.foundation.create", name},
		{"console", "GET", "org/console/foundations/" + foundation, "org.foundation.read", ""},
		{"console", "PATCH", "org/console/foundations/" + foundation, "org.foundation.update", name},
		{"console", "GET", "org/console/institutions" + filter, "org.institution.read", ""},
		{"console", "POST", "org/console/institutions", "org.institution.create", `{"name":"Contoh","foundationId":"` + foundation + `"}`},
		{"console", "PATCH", "org/console/institutions/" + unit, "org.institution.update", name},
		{"console", "GET", "org/console/units" + filter, "org.unit.list", ""},
		{"console", "POST", "org/console/units", "org.unit.create", `{"name":"Contoh","level":"mi","npsn":"00123456","institutionId":"` + unit + `","identifierChecks":[{"namespace":"npsn","evidenceRef":"` + foundation + `","checkedOn":"2026-01-01","registryUnitType":"mi"}]}`},
		{"console", "PATCH", "org/console/units/" + unit, "org.unit_identity.update", name},
		{"console", "POST", "org/console/units/" + unit + "/move", "org.unit.move", target},
		{"operator", "POST", "document/uploads", "document.upload.create", `{"purpose":"unit_logo","contentType":"image/png","sizeBytes":128}`},
		{"console", "POST", "document/console/uploads", "document.console_upload.create", `{"unitId":"` + unit + `","purpose":"billing.activation_evidence","contentType":"application/pdf","sizeBytes":128}`},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			var u, f string
			if tc.subject == "operator" && tc.path != "org/me/units" {
				u = unit
			}
			if tc.subject == "board" {
				f = foundation
			}
			request := func(h http.Handler) *httptest.ResponseRecorder {
				return call(t, h, tc.subject, tc.method, tc.path, tc.body, u, f)
			}
			if w := request(closed); w.Code != 403 {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := router(t, func(ctx huma.Context, p string) bool { return p == tc.permission && allow(ctx, p) })
			w := request(h)
			var problem app.ProblemDetails
			status, kind, title := 501, "not-implemented", "Fitur ini belum tersedia"
			// The contract router has neither a database nor an audit service.
			if strings.HasPrefix(tc.path, "org/officials") || tc.path == "org/unit" || tc.path == "org/unit/letterhead" || tc.path == "document/uploads" || tc.path == "document/console/uploads" {
				status, kind, title = 503, "unavailable", "Layanan belum tersedia."
			}
			if w.Code != status || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") || json.Unmarshal(w.Body.Bytes(), &problem) != nil || problem.Status != status || problem.Type != "https://cendekia.app/problems/"+kind || problem.Title != title {
				t.Fatalf("expected %d problem, got %d %s %s", status, w.Code, w.Header(), w.Body)
			}
		})
	}
}

func TestHomeroomTeacherCannotUpdateProfile(t *testing.T) {
	w := call(t, router(t, allow), "homeroom_teacher", "PATCH", "org/unit", `{"phone":null}`, unit, "")
	var problem app.ProblemDetails
	if w.Code != 403 || json.Unmarshal(w.Body.Bytes(), &problem) != nil || problem.Type != "https://cendekia.app/problems/forbidden" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestScopes(t *testing.T) {
	h := router(t, allow)
	if w := call(t, router(t, nil), "board", "GET", "org/foundation/units", "", "", foundation); w.Code != 403 {
		t.Fatalf("foundation without authorizer: %d", w.Code)
	}
	for _, tc := range []struct {
		subject, method, path, u, f string
		status                      int
	}{
		{"", "GET", "org/me/units", "", "", 401},
		{"operator", "GET", "org/unit", "", "", 400},
		{"operator", "GET", "org/unit", foundation, "", 403},
		{"board", "PATCH", "org/unit", unit, "", 403},
		{"operator", "GET", "org/console/foundations", "", "", 403},
		{"operator", "POST", "document/console/uploads", "", "", 403},
		{"board", "GET", "org/foundation/units", "", unit, 403},
		{"operator", "GET", "org/officials?limit=201", unit, "", 422},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, "", tc.u, tc.f); w.Code != tc.status {
			t.Errorf("%s: %d want %d", tc.path, w.Code, tc.status)
		}
	}
}

type levelPage struct {
	Items []struct {
		Code, Label, Ministry string
	}
	NextCursor *string
}

func levels(t *testing.T, query string) (int, levelPage) {
	t.Helper()
	w := call(t, router(t, nil), "operator", "GET", "org/levels"+query, "", "", "")
	var page levelPage
	if w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code, page
}

// AC-020: levels come from org with label and ministry.
func TestUnitLevels(t *testing.T) {
	code, page := levels(t, "")
	codes := make([]string, 0, len(page.Items))
	for _, l := range page.Items {
		codes = append(codes, l.Code)
	}
	if code != 200 || page.NextCursor != nil || !slices.Equal(codes, []string{"tk", "ra", "sd", "mi", "smp", "mts", "sma", "ma", "smk", "pesantren", "mdt_ula", "mdt_wustha", "mdt_ulya", "pkbm", "lkp", "office"}) {
		t.Fatalf("levels: %d %+v", code, page)
	}
	if m := page.Items[5]; m.Label != "MTs" || m.Ministry != "kemenag" {
		t.Errorf("mts = %+v, want MTs under kemenag", m)
	}
	code, first := levels(t, "?limit=4")
	if code != 200 || len(first.Items) != 4 || first.NextCursor == nil {
		t.Fatalf("first page: %d %+v", code, first)
	}
	code, rest := levels(t, "?limit=50&cursor="+*first.NextCursor)
	if code != 200 || len(rest.Items) != 12 || rest.Items[0].Code != "smp" || rest.NextCursor != nil {
		t.Fatalf("second page: %d %+v", code, rest)
	}
	for _, q := range []string{"?limit=51", "?cursor=x", "?cursor=0", "?cursor=16"} {
		if code, _ := levels(t, q); code != 422 {
			t.Errorf("%s: %d, want 422", q, code)
		}
	}
}

func TestInvalidBodies(t *testing.T) {
	h := router(t, allow)
	for _, tc := range []struct{ subject, method, path, body, u string }{
		{"operator", "PATCH", "org/unit", `{"npsn":"00123456"}`, unit},
		{"operator", "PATCH", "org/unit", `{}`, unit},
		{"operator", "PATCH", "org/unit", `{"phone":null,"unknown":true}`, unit},
		{"operator", "PATCH", "org/unit", `{"website":"https:/review.example"}`, unit},
		{"console", "PATCH", "org/console/units/" + unit, `{}`, ""},
		{"operator", "PATCH", "org/officials/" + unit, `{}`, unit},
		{"console", "POST", "org/console/units", `{"institutionId":"` + unit + `","name":"Unit","level":"mi"}`, ""},
		{"console", "PATCH", "org/console/units/" + unit, `{"level":"ra"}`, ""},
		{"console", "POST", "document/console/uploads", `{"unitId":"` + unit + `","purpose":"unit_logo","contentType":"image/png","sizeBytes":10}`, ""},
		{"operator", "POST", "document/uploads", `{"purpose":"unit_logo","contentType":"image/png","sizeBytes":0}`, unit},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, tc.u, ""); w.Code != 422 {
			t.Errorf("%s: %d, want validation error", tc.path, w.Code)
		}
	}
}

func TestFoundationSearch(t *testing.T) {
	h := router(t, allow)
	for _, tc := range []struct {
		query  string
		status int
	}{
		{"", 501},
		{"?q", 422},
		{"?q=", 422},
		{"?q=A", 422},
		{"?q=AB", 501},
		{"?q=%ZZ", 422},
		{"?q=AB&q=%ZZ", 422},
		{"?q=true", 501},
		{"?q=" + strings.Repeat("a", 100), 501},
		{"?q=" + strings.Repeat("a", 101), 422},
	} {
		w := call(t, h, "console", "GET", "org/console/foundations"+tc.query, "", "", "")
		if w.Code != tc.status {
			t.Fatalf("search %q: got %d, want %d", tc.query, w.Code, tc.status)
		}
		if tc.status == 422 {
			var problem app.ProblemDetails
			if err := json.Unmarshal(w.Body.Bytes(), &problem); err != nil {
				t.Fatal(err)
			}
			if len(problem.Errors) == 0 || problem.Errors[0].Location != "query.q" {
				t.Errorf("search %q: expected error at query.q, got %+v", tc.query, problem.Errors)
			}
		}
	}
}

func TestRequiredHeaders(t *testing.T) {
	h := router(t, allow)
	for _, tc := range []struct {
		subject, method, path, body, unitID string
		status                              int
	}{
		{"console", "PATCH", "org/console/foundations/" + foundation, `{"name":"Contoh"}`, "", 428},
		{"console", "POST", "org/console/units/" + unit + "/move", `{"institutionId":"` + unit + `"}`, "", 428},
		{"operator", "PATCH", "org/unit", `{"phone":null}`, unit, 428},
		{"operator", "POST", "org/officials/" + unit + "/cancel", "", unit, 428},
		{"console", "POST", "org/console/foundations", `{"name":"Contoh"}`, "", 422},
	} {
		w := raw(t, h, tc.subject, tc.method, tc.path, tc.body, tc.unitID, "")
		if w.Code != tc.status {
			t.Errorf("%s: %d want %d: %s", tc.path, w.Code, tc.status, w.Body)
		}
		if tc.status == http.StatusPreconditionRequired {
			var problem app.ProblemDetails
			if json.Unmarshal(w.Body.Bytes(), &problem) != nil || problem.Status != tc.status || problem.Type != "https://cendekia.app/problems/precondition-required" {
				t.Errorf("%s: expected precondition-required, got %s", tc.path, w.Body)
			}
		}
	}
}

// raw sends a request with only the headers given, unlike call.
func raw(t *testing.T, h http.Handler, subject, method, path, body, unitID, ifMatch string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(tenancy.WithSubject(t.Context(), subject), method, "/api/v1/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if unitID != "" {
		req.Header.Set(tenancy.Header, unitID)
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// Versions are positive int32 values.
func TestVersionRange(t *testing.T) {
	h := router(t, allow)
	for _, tc := range []struct {
		version string
		status  int
	}{
		{`"1"`, 501}, {`"2147483647"`, 501}, {`"2147483648"`, 422}, {`"9999999999"`, 422}, {`"0"`, 422},
	} {
		if w := raw(t, h, "console", "PATCH", "org/console/foundations/"+foundation, `{"name":"Contoh"}`, "", tc.version); w.Code != tc.status {
			t.Errorf("If-Match %s: %d, want %d: %s", tc.version, w.Code, tc.status, w.Body)
		}
	}
}

// Optional create fields may be omitted but not sent as null.
func TestCreateRefusesExplicitNull(t *testing.T) {
	h := router(t, allow)
	unitBody := `{"institutionId":"` + unit + `","name":"Unit","level":"mi","nsm":"001234567890"`
	official := `{"position":"principal","name":"Kepala","effectiveFrom":"2028-02-29"`
	for _, tc := range []struct {
		subject, path, body, u string
		status                 int
	}{
		{"console", "org/console/units", unitBody + `}`, "", 501},
		{"console", "org/console/units", unitBody + `,"npsn":null}`, "", 422},
		{"console", "org/console/units", unitBody + `,"timeZone":null}`, "", 422},
		{"operator", "org/officials", official + `}`, unit, 503},
		{"operator", "org/officials", official + `,"staffId":null}`, unit, 422},
		{"operator", "org/officials", official + `,"identifier":null}`, unit, 422},
		{"operator", "org/officials", official + `,"identifierEvidenceRef":null}`, unit, 422},
	} {
		if w := call(t, h, tc.subject, "POST", tc.path, tc.body, tc.u, ""); w.Code != tc.status {
			t.Errorf("%s: %d, want %d: %s", tc.body, w.Code, tc.status, w.Body)
		}
	}
}

func TestProfileChanges(t *testing.T) {
	h := router(t, allow)
	for _, body := range []string{`{"address":null}`, `{"website":"https://review.example"}`} {
		if w := call(t, h, "operator", "PATCH", "org/unit", body, unit, ""); w.Code != 503 {
			t.Errorf("%s: %d %s", body, w.Code, w.Body)
		}
	}
}

func TestPatchFields(t *testing.T) {
	h := router(t, allow)
	type field struct {
		key, value string
		nullable   bool
	}
	name := field{"name", `"Mawar"`, false}
	for _, tc := range []struct {
		path, subject, u string
		fields           []field
	}{
		{"org/console/foundations/" + foundation, "console", "", []field{name}},
		{"org/console/institutions/" + unit, "console", "", []field{name}},
		{"org/console/units/" + unit, "console", "", []field{
			name, {"npsn", `"AB012345"`, true}, {"nsm", `"000000001234"`, true},
			{"identifierChecks", `[{"namespace":"npsn","evidenceRef":"` + unit + `","checkedOn":"2028-02-29","registryUnitType":"mi"}]`, false},
		}},
		{"org/officials/" + unit, "operator", unit, []field{
			name, {"effectiveFrom", `"2028-02-29"`, false}, {"identifier", `{"kind":"nip","value":"123"}`, true}, {"identifierEvidenceRef", `"` + unit + `"`, false},
		}},
		{"org/unit", "operator", unit, []field{
			{"timeZone", `"Asia/Jakarta"`, false}, {"phone", `"+628111111111"`, true},
			{"address", `{"street":"Satu","village":"Dua","district":"Tiga","regency":"Empat","province":"Lima","postalCode":"00123"}`, true},
			{"email", `"review@example.test"`, true}, {"website", `"https://review.example"`, true},
			{"letterheadTagline", `"Mawar"`, true}, {"logoUploadId", `"` + unit + `"`, true},
		}},
	} {
		accepted := 501
		if strings.HasPrefix(tc.path, "org/officials") || tc.path == "org/unit" {
			accepted = 503
		}
		for i, f := range tc.fields {
			t.Run(tc.path+"/"+f.key, func(t *testing.T) {
				check := func(body string, want int) {
					t.Helper()
					if w := call(t, h, tc.subject, "PATCH", tc.path, body, tc.u, ""); w.Code != want {
						t.Errorf("%s: got %d, want %d: %s", body, w.Code, want, w.Body)
					}
				}
				// Omit the field while changing a sibling. Single-field patches would be empty.
				if len(tc.fields) == 1 {
					check("{}", 422)
				} else {
					other := tc.fields[(i+1)%len(tc.fields)]
					check(`{"`+other.key+`":`+other.value+`}`, accepted)
				}
				want := 422
				if f.nullable {
					want = accepted
				}
				check(`{"`+f.key+`":null}`, want)
				check(`{"`+f.key+`":`+f.value+`}`, accepted)
			})
		}
	}
}

func TestWebsiteRequiresHost(t *testing.T) {
	h := router(t, allow)
	for _, site := range []string{"https://", "https:///path", "https://?x=y", "https://:443", "https://user@", "http://review.example"} {
		if w := call(t, h, "operator", "PATCH", "org/unit", `{"website":"`+site+`"}`, unit, ""); w.Code != 422 {
			t.Errorf("%s: got %d", site, w.Code)
		}
	}
}

func (memberships) ResolveFoundation(_ context.Context, subject string, f value.ID) (tenancy.Scope, error) {
	if subject != "board" || f.String() != foundation {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	id, _ := value.ParseID(unit)
	return tenancy.Scope{Subject: subject, Foundation: f, Units: []value.ID{id}}, nil
}
