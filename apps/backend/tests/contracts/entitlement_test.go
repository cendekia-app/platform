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
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
)

// entitlementRouter serves only the entitlement module, with grant as its authorizer (nil: none).
func entitlementRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(app.Kernel(t.Context(), config.Config{Env: config.Local, DatabaseURL: "postgres://localhost/contract", DBMaxConns: 1}, slog.New(slog.DiscardHandler)), entitlement.Module, fx.Populate(&routes))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	// Close the lazy pool so the live endpoint exercises its unavailable-store response.
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := a.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
	for i, r := range routes.All {
		if r.Contracts != nil && grant != nil {
			orig := r.Contracts
			routes.All[i].Contracts = func(c app.Contracts) {
				c.Allow = func(ctx huma.Context, p string) bool {
					if sub, ok := tenancy.SubjectFrom(ctx.Context()); ok && sub == unit && tenancy.IsConsoleIdentity(ctx.Context()) {
						ctx = huma.WithContext(ctx, tenancy.WithSubject(ctx.Context(), "console"))
					}
					return grant(ctx, p)
				}
				orig(c)
			}
		}
	}
	h, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: routes.All, Resolver: memberships{}, Config: config.Config{Env: config.Local, ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sub, ok := tenancy.SubjectFrom(r.Context()); ok && sub == "console" {
			ctx := tenancy.WithConsoleIdentity(tenancy.WithSubject(r.Context(), unit))
			r = r.WithContext(ctx)
		}
		h.ServeHTTP(w, r)
	})
}

const (
	agreement  = `{"foundationId":"` + foundation + `","reference":"PKS/CDK/2026/001","planCode":"pilot","studentQuota":300,"startsOn":"2027-01-01","endsOn":"2027-12-31"}`
	activation = `{"unitId":"` + unit + `","module":"finance","startsOn":"2027-01-01","endsOn":"2027-06-30"}`
	flagValue  = `{"key":"finance.teller_deposit","unitId":"` + unit + `","enabled":true,"reason":"Uji coba setoran teller"}`
)

func TestEntitlementContracts(t *testing.T) {
	closed := entitlementRouter(t, nil)
	ag := "entitlement/console/agreements/" + unit
	fv := "entitlement/console/flag-values/" + unit
	for _, tc := range []struct{ subject, method, path, permission, body string }{
		{"operator", "GET", "entitlement/entitlements", "entitlement.module.read", ""},
		{"operator", "GET", "entitlement/student-quota", "entitlement.quota.read", ""},
		{"operator", "GET", "entitlement/agreement", "entitlement.agreement.read", ""},
		{"operator", "GET", "entitlement/flags?limit=50", "entitlement.unit_flag.read", ""},
		{"console", "GET", "entitlement/console/modules", "entitlement.agreement.read", ""},
		{"console", "GET", "entitlement/console/agreements?foundationId=" + foundation + "&activeOn=2027-03-01", "entitlement.agreement.read", ""},
		{"console", "POST", "entitlement/console/agreements", "entitlement.agreement.create", agreement},
		{"console", "POST", "entitlement/console/agreements", "entitlement.agreement.create",
			strings.Replace(agreement, `"endsOn":"2027-12-31"`, `"endsOn":"2027-12-31","note":"Termasuk paket tabungan"`, 1)},
		{"console", "GET", ag, "entitlement.agreement.read", ""},
		{"console", "PATCH", ag, "entitlement.agreement.update", `{"studentQuota":350}`},
		{"console", "PATCH", ag, "entitlement.agreement.update", `{"endsOn":"2028-06-30","note":"Diperpanjang"}`},
		{"console", "PATCH", ag, "entitlement.agreement.update", `{"planCode":"standard_2027"}`},
		{"console", "GET", ag + "/activations?unitId=" + unit + "&module=finance", "entitlement.activation.read", ""},
		{"console", "POST", ag + "/activations", "entitlement.activation.create", activation},
		{"console", "PATCH", "entitlement/console/activations/" + unit, "entitlement.activation.update", `{"endsOn":"2027-12-31"}`},
		{"console", "GET", ag + "/quota-checks?allowed=false", "entitlement.agreement.read", ""},
		{"console", "GET", "entitlement/console/flags", "entitlement.flag.read", ""},
		{"console", "GET", "entitlement/console/flag-values?key=finance.teller_deposit&scope=unit", "entitlement.flag.read", ""},
		{"console", "POST", "entitlement/console/flag-values", "entitlement.flag.update", flagValue},
		{"console", "POST", "entitlement/console/flag-values", "entitlement.flag.update",
			strings.Replace(flagValue, `"unitId":"`+unit+`",`, "", 1)},
		{"console", "PATCH", fv, "entitlement.flag.update", `{"enabled":false,"reason":"Kembali ke bawaan"}`},
		{"console", "POST", fv + "/remove", "entitlement.flag.update", `{"reason":"Uji coba selesai"}`},
		{"console", "GET", "entitlement/console/flag-changes?unitId=" + unit, "entitlement.flag.read", ""},
	} {
		u := ""
		if tc.subject == "operator" {
			u = unit
		}
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			if w := call(t, closed, tc.subject, tc.method, tc.path, tc.body, u, ""); !isProblem(w, http.StatusForbidden) {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := entitlementRouter(t, func(ctx huma.Context, p string) bool { return p == tc.permission && allow(ctx, p) })
			w := call(t, h, tc.subject, tc.method, tc.path, tc.body, u, "")
			switch tc.path {
			case "entitlement/console/modules":
				if w.Code != http.StatusOK {
					t.Fatalf("expected 200 catalogue, got %d %s", w.Code, w.Body)
				}
			case ag + "/activations":
				wantStatus := http.StatusServiceUnavailable
				if tc.method == http.MethodPost {
					wantStatus = http.StatusUnprocessableEntity
				}
				if !isProblem(w, wantStatus) {
					t.Fatalf("expected %d problem, got %d %s", wantStatus, w.Code, w.Body)
				}
			default:
				if !isProblem(w, http.StatusServiceUnavailable) {
					t.Fatalf("expected 503 problem, got %d %s", w.Code, w.Body)
				}
			}
		})
	}
}

func TestEntitlementScopesAndValidation(t *testing.T) {
	h := entitlementRouter(t, allow)
	ag := "entitlement/console/agreements/" + unit
	fv := "entitlement/console/flag-values/" + unit
	for _, tc := range []struct {
		subject, method, path, body, u string
		status                         int
	}{
		{"", "GET", "entitlement/entitlements", "", unit, http.StatusUnauthorized},
		{"operator", "GET", "entitlement/entitlements", "", "", http.StatusBadRequest},
		{"board", "GET", "entitlement/student-quota", "", unit, http.StatusForbidden},
		{"operator", "GET", "entitlement/console/agreements", "", "", http.StatusForbidden},
		{"operator", "GET", "entitlement/flags?limit=201", "", unit, http.StatusUnprocessableEntity},
		{"console", "GET", "entitlement/console/agreements?activeOn=2027-13-01", "", "", http.StatusUnprocessableEntity},
		{"console", "POST", "entitlement/console/agreements", strings.Replace(agreement, "300", "0", 1), "", http.StatusUnprocessableEntity},
		{"console", "POST", "entitlement/console/agreements", strings.Replace(agreement, `"reference":"PKS/CDK/2026/001"`, `"reference":""`, 1), "", http.StatusUnprocessableEntity},
		{"console", "POST", "entitlement/console/agreements", strings.Replace(agreement, `"endsOn":"2027-12-31"`, `"endsOn":"2027-12-31","note":null`, 1), "", http.StatusUnprocessableEntity},
		{"console", "POST", "entitlement/console/agreements", strings.Replace(agreement, `"planCode":"pilot",`, "", 1), "", http.StatusUnprocessableEntity},
		{"console", "POST", "entitlement/console/agreements", strings.Replace(agreement, `"pilot"`, `"paket-a"`, 1), "", http.StatusUnprocessableEntity},
		{"board", "GET", "entitlement/agreement", "", unit, http.StatusForbidden},
		{"operator", "GET", "entitlement/agreement", "", "", http.StatusBadRequest},
		{"console", "PATCH", ag, `{}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", ag, `{"note":null}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", ag, `{"planCode":null}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", ag, `{"planCode":"Pilot"}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", ag, `{"foundationId":"` + foundation + `"}`, "", http.StatusUnprocessableEntity},
		{"console", "GET", ag + "/activations?module=Finance", "", "", http.StatusUnprocessableEntity},
		{"console", "POST", ag + "/activations", strings.Replace(activation, "finance", "Keuangan", 1), "", http.StatusUnprocessableEntity},
		{"console", "PATCH", "entitlement/console/activations/" + unit, `{}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", "entitlement/console/activations/" + unit, `{"module":"savings"}`, "", http.StatusUnprocessableEntity},
		{"console", "GET", ag + "/quota-checks?allowed=maybe", "", "", http.StatusUnprocessableEntity},
		{"console", "GET", "entitlement/console/flag-values?scope=foundation", "", "", http.StatusUnprocessableEntity},
		{"console", "POST", "entitlement/console/flag-values", strings.Replace(flagValue, "finance.teller_deposit", "teller", 1), "", http.StatusUnprocessableEntity},
		{"console", "POST", "entitlement/console/flag-values", strings.Replace(flagValue, `"unitId":"`+unit+`"`, `"unitId":null`, 1), "", http.StatusUnprocessableEntity},
		{"console", "POST", "entitlement/console/flag-values", strings.Replace(flagValue, "Uji coba setoran teller", "ok", 1), "", http.StatusUnprocessableEntity},
		{"console", "PATCH", fv, `{"enabled":true}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", fv + "/remove", `{}`, "", http.StatusUnprocessableEntity},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, tc.u, ""); !isProblem(w, tc.status) {
			t.Errorf("%s %s %s: %d want %d: %s", tc.method, tc.path, tc.body, w.Code, tc.status, w.Body)
		}
	}
}
