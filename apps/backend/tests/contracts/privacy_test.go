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
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

// privacyRouter serves only the privacy module, with grant as its authorizer (nil: none).
func privacyRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(app.Kernel(t.Context(), config.Config{Env: config.Local, DatabaseURL: "postgres://127.0.0.1:1/unused", DBMaxConns: 1}, slog.New(slog.DiscardHandler)), privacy.Module, fx.Populate(&routes))
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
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
	decision = `{"studentId":"` + unit + `","guardianId":"` + unit + `","authorityId":"` + unit + `","purposeId":"` + unit +
		`","decision":"given","noticeId":"` + unit + `","evidence":"witnessed_in_person","decidedOn":"2027-01-04"}`
	dsr = `{"subjectType":"student","subjectId":"` + unit + `","requesterRelation":"guardian_of_student","type":"access",` +
		`"identityCheck":"identity_card_seen","receivedAt":"2027-01-04T08:00:00+07:00"}`
	note     = `{"note":"Data sudah diberikan"}`
	noticeIn = `{"effectiveFrom":"2027-02-01","title":"Pemberitahuan privasi","body":"` + synthetic100 + `"}`
	purpose  = `{"code":"guardian_email","title":"Surel wali","description":"Kirim kabar sekolah lewat surel."}`
	incident = `{"foundationId":"` + foundation + `","unitIds":["` + unit + `"],"detectedAt":"2027-01-04T08:00:00+07:00",` +
		`"severity":"minor","summary":"Laptop kantor hilang di ruang guru."}`
	sent = `{"channel":"email","sentAt":"2027-01-04T10:00:00+07:00","exposureCategories":"Nama","exposureTimingAndMethod":"Laptop",` +
		`"mitigationAndRecovery":"Kata sandi diganti","evidenceRef":"` + unit + `","complete":true}`
	synthetic100 = "Contoh isi pemberitahuan privasi untuk uji kontrak. Teks ini sintetis dan tidak memuat data pribadi apa pun sama sekali."
)

func TestPrivacyContracts(t *testing.T) {
	closed := privacyRouter(t, nil)
	f := "privacy/console/foundations/" + foundation
	for _, tc := range []struct{ subject, method, path, permission, body string }{
		{"operator", "GET", "privacy/notices/current", "privacy.notice.read", ""},
		{"operator", "GET", "privacy/consent-purposes?active=true", "privacy.consent.read", ""},
		{"operator", "GET", "privacy/consent-decisions?studentId=" + unit + "&latestOnly=false", "privacy.consent.read", ""},
		{"operator", "POST", "privacy/consent-decisions", "privacy.consent.record", decision},
		{"operator", "GET", "privacy/data-subject-requests?status=received", "privacy.request.read", ""},
		{"operator", "POST", "privacy/data-subject-requests", "privacy.request.create", dsr},
		{"operator", "POST", "privacy/data-subject-requests", "privacy.request.create", withField(dsr, `"description":"Minta salinan data nilai"`)},
		{"operator", "GET", "privacy/data-subject-requests/" + unit, "privacy.request.read", ""},
		{"operator", "POST", "privacy/data-subject-requests/" + unit + "/start", "privacy.request.update", ""},
		{"operator", "POST", "privacy/data-subject-requests/" + unit + "/complete", "privacy.request.update", note},
		{"operator", "POST", "privacy/data-subject-requests/" + unit + "/refuse", "privacy.request.refuse", note},
		{"console", "GET", f + "/notices", "privacy.notice.manage", ""},
		{"console", "POST", f + "/notices", "privacy.notice.manage", noticeIn},
		{"console", "GET", f + "/consent-purposes", "privacy.purpose.manage", ""},
		{"console", "POST", f + "/consent-purposes", "privacy.purpose.manage", purpose},
		{"console", "POST", "privacy/console/consent-purposes/" + unit + "/deactivate", "privacy.purpose.manage", ""},
		{"console", "GET", "privacy/console/incidents?status=open", "privacy.incident.manage", ""},
		{"console", "POST", "privacy/console/incidents", "privacy.incident.manage", incident},
		{"console", "POST", "privacy/console/incidents", "privacy.incident.manage", withField(incident, `"publicNoticeRequired":false,"affectedSubjectCount":0`)},
		{"console", "PATCH", "privacy/console/incidents/" + unit, "privacy.incident.manage", `{"status":"contained"}`},
		{"console", "PATCH", "privacy/console/incidents/" + unit, "privacy.incident.manage", `{"publicNoticeRequired":false,"affectedSubjectCount":0}`},
		{"console", "POST", "privacy/console/incidents/" + unit + "/notices", "privacy.incident.manage", `{"recipient":"public"}`},
		{"console", "POST", "privacy/console/incident-notices/" + unit + "/send", "privacy.incident.manage", sent},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			var u string
			if tc.subject == "operator" {
				u = unit
			}
			if w := call(t, closed, tc.subject, tc.method, tc.path, tc.body, u, ""); !isProblem(w, http.StatusForbidden) {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := privacyRouter(t, func(ctx huma.Context, p string) bool { return p == tc.permission && allow(ctx, p) })
			if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, u, ""); !notImplemented(w) {
				t.Fatalf("expected 501 problem, got %d %s", w.Code, w.Body)
			}
		})
	}
}

func TestPrivacyScopesAndValidation(t *testing.T) {
	h := privacyRouter(t, allow)
	for _, tc := range []struct {
		subject, method, path, body, u string
		status                         int
	}{
		{"", "GET", "privacy/notices/current", "", unit, http.StatusUnauthorized},
		{"operator", "GET", "privacy/consent-purposes", "", "", http.StatusBadRequest},
		{"board", "POST", "privacy/data-subject-requests", dsr, unit, http.StatusForbidden},
		{"operator", "GET", "privacy/console/incidents", "", "", http.StatusForbidden},
		{"operator", "GET", "privacy/consent-purposes?active=maybe", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "privacy/data-subject-requests?status=lost", "", unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "privacy/consent-decisions", strings.Replace(decision, `"given"`, `"maybe"`, 1), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "privacy/data-subject-requests/" + unit + "/refuse", `{"note":"x"}`, unit, http.StatusUnprocessableEntity},
		{"console", "POST", "privacy/console/incidents", strings.Replace(incident, `["`+unit+`"]`, `[]`, 1), "", http.StatusUnprocessableEntity},
		{"console", "POST", "privacy/console/incidents", strings.Replace(incident, unit, "nope", 1), "", http.StatusUnprocessableEntity},
		{"operator", "POST", "privacy/consent-decisions", withField(decision, `"uploadId":null`), unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "privacy/data-subject-requests", withField(dsr, `"description":null`), unit, http.StatusUnprocessableEntity},
		{"console", "POST", "privacy/console/incidents", withField(incident, `"processorAwareAt":null`), "", http.StatusUnprocessableEntity},
		{"console", "POST", "privacy/console/incidents", withField(incident, `"controllerAwareAt":null`), "", http.StatusUnprocessableEntity},
		{"console", "POST", "privacy/console/incidents", withField(incident, `"publicNoticeRequired":null`), "", http.StatusUnprocessableEntity},
		{"console", "POST", "privacy/console/incidents", withField(incident, `"affectedSubjectCount":null`), "", http.StatusUnprocessableEntity},
		{"console", "PATCH", "privacy/console/incidents/" + unit, `{}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", "privacy/console/incidents/" + unit, `{"status":"open"}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", "privacy/console/incidents/" + unit, `{"publicNoticeRequired":null}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", "privacy/console/incidents/" + unit, `{"status":"closed","summary":null}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "privacy/console/foundations/" + foundation + "/consent-purposes", `{"code":"X","title":"Surel","description":"Kirim kabar sekolah."}`, "", http.StatusUnprocessableEntity},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, tc.u, ""); !isProblem(w, tc.status) {
			t.Errorf("%s %s: %d want %d: %s", tc.method, tc.path, w.Code, tc.status, w.Body)
		}
	}
}

// withField adds one member to a JSON object body.
func withField(body, member string) string {
	return strings.TrimSuffix(body, "}") + "," + member + "}"
}
