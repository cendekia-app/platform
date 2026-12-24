package contracts

import (
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
)

// importerRouter serves only the importer module, with grant as its authorizer (nil: none).
func importerRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger, importer.Module, fx.Populate(&routes))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	for i, r := range routes.All {
		if r.Contracts != nil && grant != nil {
			routes.All[i].Contracts = func(c app.Contracts) { c.Allow = grant; r.Contracts(c) }
		}
	}
	h, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: routes.All, Resolver: memberships{}, Config: config.Config{Env: config.Local, ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

const (
	importIn = `{"uploadId":"` + unit + `","kind":"workbook","source":"client_submission","provenance":{"origin":"school_workbook",` +
		`"sourceUnit":{"namespace":"npsn","identifier":"20100001"},"extractedOn":"2027-01-04","templateRevision":"1"}}`
	exclusionsIn = `{"rows":[{"sheet":"students","rowNumber":2}],"excluded":true}`
	commitIn     = `{"previewDigest":"` + digest64 + `","acknowledgeWarnings":false}`
	digest64     = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	exportIn     = `{"source":"people.students","format":"csv","filters":{"status":"active"}}`
)

func TestImporterContracts(t *testing.T) {
	closed := importerRouter(t, nil)
	one := "importer/imports/" + unit
	for _, tc := range []struct{ method, path, permission, body string }{
		{"GET", "importer/templates", "importer.template.read", ""},
		{"GET", "importer/templates/class_groups", "importer.template.read", ""},
		{"POST", "importer/imports", "importer.import.create", importIn},
		{"POST", "importer/imports", "importer.import.create", withField(importIn, `"semesterId":"`+unit+`"`)},
		{"GET", "importer/imports?status=has_errors", "importer.import.read", ""},
		{"GET", one, "importer.import.read", ""},
		{"GET", one + "/rows?sheet=students&outcome=error", "importer.import.read", ""},
		{"POST", one + "/exclusions", "importer.import.create", exclusionsIn},
		{"POST", one + "/commit", "importer.import.commit", commitIn},
		{"POST", one + "/cancel", "importer.import.create", ""},
		{"GET", one + "/error-report?format=csv", "importer.import.read", ""},
		{"GET", "importer/completeness", "importer.completeness.read", ""},
		{"GET", "importer/export-sources", "importer.export.read", ""},
		{"POST", "importer/exports", "importer.export.create", exportIn},
		{"POST", "importer/exports", "importer.export.create", withField(exportIn, `"csvDelimiter":"semicolon"`)},
		{"POST", "importer/exports", "importer.export.create", `{"source":"importer.school_copy","format":"zip","csvDelimiter":"semicolon"}`},
		{"GET", "importer/exports?status=succeeded", "importer.export.read", ""},
		{"GET", "importer/exports/" + unit, "importer.export.read", ""},
		{"GET", "importer/jobs/" + unit, "importer.import.read", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			if w := call(t, closed, "operator", tc.method, tc.path, tc.body, unit, ""); !isProblem(w, http.StatusForbidden) {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := importerRouter(t, func(ctx huma.Context, p string) bool { return p == tc.permission && allow(ctx, p) })
			if w := call(t, h, "operator", tc.method, tc.path, tc.body, unit, ""); !notImplemented(w) {
				t.Fatalf("expected 501 problem, got %d %s", w.Code, w.Body)
			}
		})
	}
	h := importerRouter(t, func(ctx huma.Context, p string) bool {
		return p == "importer.completeness.read" && ctx.Header("X-Foundation-ID") == foundation
	})
	if w := call(t, h, "board", "GET", "importer/foundation/completeness", "", "", foundation); !notImplemented(w) {
		t.Errorf("foundation completeness: %d %s", w.Code, w.Body)
	}
}

func TestImporterScopesAndValidation(t *testing.T) {
	h := importerRouter(t, allow)
	one := "importer/imports/" + unit
	for _, tc := range []struct {
		subject, method, path, body, u string
		status                         int
	}{
		{"", "GET", "importer/imports", "", unit, http.StatusUnauthorized},
		{"operator", "GET", "importer/imports", "", "", http.StatusBadRequest},
		{"board", "POST", "importer/imports", importIn, unit, http.StatusForbidden},
		{"teller", "POST", "importer/imports", importIn, unit, http.StatusForbidden},
		{"principal", "POST", "importer/imports", importIn, unit, http.StatusForbidden},
		{"teller", "POST", one + "/commit", commitIn, unit, http.StatusForbidden},
		{"principal", "POST", one + "/commit", commitIn, unit, http.StatusForbidden},
		{"operator", "GET", "importer/templates/payroll", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", one + "/rows?outcome=lost", "", unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "importer/imports", withField(importIn, `"semesterId":null`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "importer/imports", withField(importIn, `"unitId":"`+unit+`"`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "importer/imports", importIn[:20], unit, http.StatusBadRequest},
		{"operator", "POST", one + "/exclusions", `{"rows":[],"excluded":true}`, unit, http.StatusUnprocessableEntity},
		{"operator", "POST", one + "/exclusions", strings.Replace(exclusionsIn, "2}", "1}", 1), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", one + "/commit", strings.Replace(commitIn, digest64, "abc", 1), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "importer/exports", strings.Replace(exportIn, `"active"`, `"a\u0000b"`, 1), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "importer/exports", strings.Replace(exportIn, "people.students", "students", 1), unit, http.StatusUnprocessableEntity},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, tc.u, ""); !isProblem(w, tc.status) {
			t.Errorf("%s %s: %d want %d: %s", tc.method, tc.path, w.Code, tc.status, w.Body)
		}
	}
}
