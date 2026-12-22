package contracts

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// settingRouter serves only the setting module, with grant as its authorizer (nil: none).
func settingRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(
		fx.NopLogger,
		fx.Supply(config.Config{DatabaseURL: "postgres://unused:unused@127.0.0.1:1/unused", DBMaxConns: 1}),
		fx.Provide(func() value.Clock { return value.SystemClock{} }, func() context.Context { return t.Context() }),
		setting.Module,
		fx.Populate(&routes),
	)
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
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
	policyChange = `{"key":"finance.withdrawal_max_amount","value":{"amount":500000},"effectiveFrom":"2027-02-01","reason":"Batas penarikan harian"}`
	customField  = `{"entity":"student","key":"nomor_loker","label":"Nomor loker","type":"text","maxLength":10}`
	choiceField  = `{"entity":"guardian","key":"pekerjaan","label":"Pekerjaan","type":"choice","required":true,` +
		`"options":[{"value":"petani","label":"Petani"},{"value":"guru","label":"Guru"}],"position":2}`
)

func TestSettingContracts(t *testing.T) {
	closed := settingRouter(t, nil)
	for _, tc := range []struct{ method, path, permission, body string }{
		{"GET", "setting/custom-fields?entity=student&active=true", "setting.custom_field.read", ""},
		{"POST", "setting/custom-fields", "setting.custom_field.create", customField},
		{"POST", "setting/custom-fields", "setting.custom_field.create", choiceField},
		{"PATCH", "setting/custom-fields/" + unit, "setting.custom_field.update", `{"label":"Loker"}`},
		{"PATCH", "setting/custom-fields/" + unit, "setting.custom_field.update", `{"required":false,"position":0}`},
		{"POST", "setting/custom-fields/" + unit + "/archive", "setting.custom_field.update", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			if w := call(t, closed, "operator", tc.method, tc.path, tc.body, unit, ""); !isProblem(w, http.StatusForbidden) {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := settingRouter(t, func(ctx huma.Context, p string) bool { return p == tc.permission && allow(ctx, p) })
			if w := call(t, h, "operator", tc.method, tc.path, tc.body, unit, ""); !notImplemented(w) {
				t.Fatalf("expected 501 problem, got %d %s", w.Code, w.Body)
			}
		})
	}
}

// TestNumberSeriesNeedsPermission: the number series operations are served (ST-09.2, tested against Postgres in
// the module); without a grant they answer 403 before touching storage.
func TestNumberSeriesNeedsPermission(t *testing.T) {
	closed := settingRouter(t, nil)
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "setting/number-series", ""},
		{"PATCH", "setting/number-series/" + unit, `{"format":"KW/{ROM}/{YYYY}/{SEQ:5}"}`},
		{"GET", "setting/number-series/" + unit + "/issued?period=2027", ""},
	} {
		if w := call(t, closed, "operator", tc.method, tc.path, tc.body, unit, ""); !isProblem(w, http.StatusForbidden) {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body)
		}
	}
}

// The served policy operations (ST-09.1, ST-09.3) answer 403 without a grant, before touching storage.
func TestPolicyOperationsNeedPermission(t *testing.T) {
	closed := settingRouter(t, nil)
	c := "setting/policy-changes/" + unit
	for _, tc := range []struct{ method, path, permission, body string }{
		{"GET", "setting/policies?module=finance&key=finance.school_week", "setting.policy.read", ""},
		{"GET", "setting/policy-changes?status=proposed", "setting.policy.read", ""},
		{"GET", c, "setting.policy.read", ""},
		{"POST", "setting/policy-changes", "setting.policy.propose", policyChange},
		{"POST", "setting/policy-changes", "setting.policy.propose", strings.Replace(policyChange, `{"amount":500000}`, `{"noLimit":true}`, 1)},
		{"POST", "setting/policy-changes", "setting.policy.propose",
			strings.Replace(policyChange, `{"amount":500000}`, `{"denominations":[{"value":100000,"form":"note"},{"value":500,"form":"coin"}]}`, 1)},
		{"POST", "setting/policy-changes", "setting.policy.propose", strings.Replace(policyChange, `{"amount":500000}`, `{"weekdays":[1,2,3,4,5,6]}`, 1)},
		{"POST", "setting/policy-changes", "setting.policy.propose", strings.Replace(policyChange, `{"amount":500000}`, `{"timeOfDay":"13:05"}`, 1)},
		{"POST", c + "/approve", "setting.policy.approve", `{}`},
		{"POST", c + "/reject", "setting.policy.approve", `{"note":"Belum dibahas di rapat"}`},
		{"POST", c + "/withdraw", "setting.policy.propose", ""},
	} {
		if w := call(t, closed, "operator", tc.method, tc.path, tc.body, unit, ""); !isProblem(w, http.StatusForbidden) {
			t.Errorf("%s %s (%s): %d %s", tc.method, tc.path, tc.permission, w.Code, w.Body)
		}
	}
}

func TestSettingScopesAndValidation(t *testing.T) {
	h := settingRouter(t, allow)
	value := func(v string) string { return strings.Replace(policyChange, `{"amount":500000}`, v, 1) }
	for _, tc := range []struct {
		subject, method, path, body, u string
		status                         int
	}{
		{"", "GET", "setting/policies", "", unit, http.StatusUnauthorized},
		{"operator", "GET", "setting/policies", "", "", http.StatusBadRequest},
		{"board", "POST", "setting/policy-changes", policyChange, unit, http.StatusForbidden},
		{"operator", "GET", "setting/policies?key=Finance", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "setting/policy-changes?status=pending", "", unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"amount":1,"noLimit":true}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"amount":null}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"noLimit":false}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"amount":100000001}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"timeOfDay":"13:07"}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"weekdays":[1,1]}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"weekdays":[0]}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"denominations":[{"value":500,"form":"bill"}]}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"integer":731}`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes", value(`{"denominations":[` + strings.Repeat(`{},`, 3000) + `{}]}`), unit, http.StatusRequestEntityTooLarge},
		{"operator", "POST", "setting/policy-changes/" + unit + "/reject", `{"note":null}`, unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/policy-changes/" + unit + "/reject", `{}`, unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "setting/custom-fields", "", unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/custom-fields", strings.Replace(customField, "nomor_loker", "Loker", 1), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/custom-fields", strings.Replace(customField, `"maxLength":10`, `"maxLength":10,"position":null`, 1), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/custom-fields", strings.Replace(customField, `"maxLength":10`, `"maxLength":null`, 1), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "setting/custom-fields", strings.Replace(customField, `"maxLength":10`, `"required":null`, 1), unit, http.StatusUnprocessableEntity},
		{"operator", "PATCH", "setting/custom-fields/" + unit, `{}`, unit, http.StatusUnprocessableEntity},
		{"operator", "PATCH", "setting/custom-fields/" + unit, `{"label":null}`, unit, http.StatusUnprocessableEntity},
		{"operator", "PATCH", "setting/custom-fields/" + unit, `{"type":"date"}`, unit, http.StatusUnprocessableEntity},
		{"operator", "PATCH", "setting/number-series/" + unit, `{"format":"KW-{SEQ:0}"}`, unit, http.StatusUnprocessableEntity},
		{"operator", "PATCH", "setting/number-series/" + unit, `{"resetPeriod":null}`, unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "setting/number-series/" + unit + "/issued", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "setting/number-series/" + unit + "/issued?period=27", "", unit, http.StatusUnprocessableEntity},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, tc.u, ""); !isProblem(w, tc.status) {
			t.Errorf("%s %s %s: %d want %d: %s", tc.method, tc.path, tc.body, w.Code, tc.status, w.Body)
		}
	}
}
