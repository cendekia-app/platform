//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

func TestPrivacyNoticeAndDecision(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, org.Module, audit.Module, privacy.Module)
	migrate(t, d.OwnerURL, mods)
	f, u, actor := value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, u)
	if _, err := d.Owner.Exec(ctx, "INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", actor); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	cfg.PrivacyEnabled = true
	cfg.PrivacyConsentEnabled = true
	authority := &privacyAuthority{id: value.NewID()}
	forms := signedForms(value.NewID().String())
	for _, stmt := range []string{
		"INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,'operator',false)",
		"INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,'operator','operator')",
	} {
		if _, err := d.Owner.Exec(ctx, stmt, u); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Owner.Exec(ctx, "INSERT INTO privacy.consent_roles(foundation_id,effective_from,controller_ref,processor_ref) VALUES($1,'2026-01-01',uuidv7(),uuidv7())", f); err != nil {
		t.Fatal(err)
	}

	var h http.Handler
	var svc privacy.Service
	middleware := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get(tenancy.Header) != "" {
				next.ServeHTTP(w, r.WithContext(tenancy.WithSubject(r.Context(), "operator")))
				return
			}
			next.ServeHTTP(w, r.WithContext(tenancy.WithConsoleIdentity(tenancy.WithSubject(r.Context(), actor.String()))))
		})
	})
	now := time.Date(2027, 3, 1, 5, 0, 0, 0, time.UTC)
	clock := &value.FixedClock{T: now}
	kernel := fx.New(app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, fx.Provide(func() people.Service { return authority }, func() document.UploadClaimer { return forms }), app.OnFirstUse, app.Handler(&h), fx.Populate(&svc), fx.Supply(fx.Annotated{Group: "api_middleware", Target: middleware}), fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
	if err := kernel.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = kernel.Stop(context.Background()) }()
	callP := func(method, path, body, key string, want int) string {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/privacy/console/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		if method == "PATCH" {
			req.Header.Set("If-Match", `"`+key+`"`)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("want %d got %d %s", want, w.Code, w.Body)
		}
		return w.Body.String()
	}

	tenant := func(path, body, key, accept string, want int) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/privacy/"+path, strings.NewReader(body))
		req.Header.Set(tenancy.Header, u.String())
		req.Header.Set("Accept", accept)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %d: %s", path, w.Code, w.Body)
		}
		return w.Body.String()
	}
	base := "foundations/" + f.String() + "/"
	tenant("notices/current", "", "", "application/json", 404)
	notice := func(day string) string {
		return fmt.Sprintf(`{"title":"Privasi","body":"%s","effectiveFrom":"%s"}`, strings.Repeat("Isi pemberitahuan. ", 10), day)
	}
	callP("POST", base+"notices", notice("2027-02-01"), "past", 422)
	key := func(data string) string {
		t.Helper()
		var r struct{ ID string }
		if json.Unmarshal([]byte(data), &r) != nil || r.ID == "" {
			t.Fatal("missing id")
		}
		return r.ID
	}
	callP("POST", base+"notices", strings.Replace(notice("2027-03-01"), "Isi", "\u0633", 1), "glyph", 422)
	first := key(callP("POST", base+"notices", notice("2027-03-01"), "today", 201))
	next := key(callP("POST", base+"notices", notice("2027-03-02"), "future", 201))
	if key(tenant("notices/current", "", "", "application/json", 200)) != first || !strings.HasPrefix(tenant("notices/current", "", "", "application/pdf", 200), "%PDF") {
		t.Fatal("current notice")
	}
	clock.T = clock.T.Add(24 * time.Hour)
	if key(tenant("notices/current", "", "", "application/json", 200)) != next {
		t.Fatal("notice version")
	}
	purpose := key(callP("POST", base+"consent-purposes", `{"code":"guardian_email","title":"Kabar","description":"Kabar untuk wali"}`, "new", 201))
	listed := func(f string, want ...string) {
		t.Helper()
		var page struct {
			Items []struct {
				ID     string
				Active bool
			}
		}
		if err := json.Unmarshal([]byte(callP("GET", "foundations/"+f+"/consent-purposes", "", "", 200)), &page); err != nil {
			t.Fatal(err)
		}
		got := make([]string, 0, len(page.Items))
		for _, p := range page.Items {
			got = append(got, fmt.Sprint(p.ID, p.Active))
		}
		if !slices.Equal(got, want) {
			t.Fatalf("purposes of %s: %v, want %v", f, got, want)
		}
	}
	listed(f.String(), purpose+"true")
	listed(value.NewID().String())
	student, guardian := value.NewID(), value.NewID()
	decision := fmt.Sprintf(`{"studentId":"%s","guardianId":"%s","authorityId":"%s","purposeId":"%s","decision":"given","noticeId":"%s","evidence":"witnessed_in_person","decidedOn":"2027-03-02"}`, student, guardian, authority.id, purpose, next)
	refused := func(body, reason string) {
		t.Helper()
		if got := tenant("consent-decisions", body, reason, "", 422); !strings.Contains(got, reason) {
			t.Fatalf("want %s, got %s", reason, got)
		}
	}
	refused(strings.Replace(decision, next, first, 1), "notice-not-current")
	refused(strings.Replace(decision, "witnessed_in_person", "signed_form", 1), "evidence-required")
	refused(strings.Replace(decision, guardian.String(), unknownGuardian.String(), 1), "guardian-not-found")
	tenant("consent-decisions", decision, "grant", "", 201)
	scoped := tenancy.With(ctx, tenancy.Scope{Unit: u, Foundation: f, Write: true, Subject: "operator"})
	check := func(student value.ID, want bool) {
		t.Helper()
		got, e := svc.HasConsent(scoped, student, guardian, "guardian_email")
		if e != nil || got != want {
			t.Fatal(got, e)
		}
	}
	check(student, true)
	check(value.NewID(), false)
	held := authority.id
	authority.id = value.NewID()
	check(student, false)
	authority.id = held
	check(student, true)
	tenant("consent-decisions", strings.Replace(decision, "given", "withdrawn", 1), "changed-mind", "", 201)
	check(student, false)
	// The guardian signs on paper this time: the photo becomes the evidence.
	paper := strings.Replace(decision, `"evidence":"witnessed_in_person"`, `"evidence":"signed_form","uploadId":"`+string(forms)+`"`, 1)
	tenant("consent-decisions", strings.Replace(paper, string(forms), value.NewID().String(), 1), "no-photo", "", 422)
	tenant("consent-decisions", paper, "paper", "", 201)
	check(student, true)
	callP("POST", "consent-purposes/"+purpose+"/deactivate", "{}", "off", 200)
	listed(f.String(), purpose+"false")
	refused(decision, "purpose-inactive")
	check(student, false)
	tenant("consent-decisions", strings.Replace(decision, "given", "withdrawn", 1), "withdraw", "", 201)
	check(student, false)
}

// signedForms holds one uploaded photo of a signed form, by its id.
type signedForms string

func (s signedForms) ClaimUpload(_ context.Context, _ pgx.Tx, _ *org.UnitID, upload value.ID, purpose string) (document.StoredFile, error) {
	if upload.String() != string(s) || purpose != "privacy.consent_form" {
		return document.StoredFile{}, document.ErrUploadInvalid
	}
	return document.StoredFile{}, nil
}

type privacyAuthority struct {
	people.Service
	id value.ID
}

// unknownGuardian has no pupil in the school.
var unknownGuardian = value.NewID()

func (p *privacyAuthority) Guardian(_ context.Context, id value.ID) (people.GuardianInfo, error) {
	if id == unknownGuardian {
		return people.GuardianInfo{}, people.ErrNotFound
	}
	return people.GuardianInfo{}, nil
}
func (p *privacyAuthority) GuardianAuthority(context.Context, value.ID, value.ID, value.Date) (value.ID, value.Date, *value.Date, error) {
	return p.id, value.Date{}, nil, nil
}
func (p *privacyAuthority) GuardianAuthoritiesIn(_ context.Context, _ pgx.Tx, pairs []people.ChildGuardian, _ value.Date) (map[people.ChildGuardian]value.ID, error) {
	return map[people.ChildGuardian]value.ID{pairs[0]: p.id}, nil
}
