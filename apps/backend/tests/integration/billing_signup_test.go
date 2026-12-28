//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

type signupCaller struct{}

type signupCallerKey struct{}

func (signupCaller) Key(ctx context.Context) string {
	key, _ := ctx.Value(signupCallerKey{}).(string)
	return key
}

func (signupCaller) VerifiedEmail(ctx context.Context) (string, error) {
	if (signupCaller{}).Key(ctx) == signupUnverified {
		return "", auth.ErrEmailUnverified
	}
	return "pemohon@example.test", nil
}

var (
	signupFirst      = strings.Repeat("a", 64)
	signupSecond     = strings.Repeat("b", 64)
	signupUnverified = strings.Repeat("c", 64)
)

type signupFixture struct {
	handler http.Handler
	owner   *pgxpool.Pool
	appURL  string
}

type signupView struct {
	ID, State, FoundationName, FoundationID, DeclineReason string
	Version                                                int
	Contact                                                *struct{ Name, Email string }
	Units                                                  []struct{ Name string }
	Items                                                  []struct{ ID, Code string }
}

func newSignupFixture(t *testing.T) *signupFixture {
	t.Helper()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	f := &signupFixture{owner: d.Owner, appURL: d.AppURL}
	f.exec(t, `INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('billing.self_serve_signup',NULL,true)`)
	f.exec(t, `INSERT INTO billing.plan(id,code,name,term,rate_per_student_month,term_multiplier_bp,unit_floor_month,onboarding_fee,created_by,active,published) VALUES
 (uuidv7(),'terbit','Paket Terbit','one_year',2500,10000,150000,0,'test',true,true),
 (uuidv7(),'khusus','Paket Khusus','one_year',100,10000,0,0,'test',true,false),
 (uuidv7(),'lama','Paket Lama','one_year',100,10000,0,0,'test',false,true)`)
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger, app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), modules.All,
		fx.Decorate(func() auth.Caller { return signupCaller{} }), fx.Populate(&routes))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	var billing []app.Routes
	for _, r := range routes.All {
		if r.Module == "billing" {
			register := r.Contracts
			r.Contracts = func(c app.Contracts) {
				c.Allow = func(huma.Context, string) bool { return true }
				register(c)
			}
			billing = append(billing, r)
		}
	}
	var err error
	f.handler, err = app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: billing, Resolver: staticResolver{}, Config: config.Config{Env: config.Local, ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *signupFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.owner.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// call sends a request as a person without an account, as nobody when who is empty, or as console staff.
func (f *signupFixture) call(ctx context.Context, who, method, path string, version int, body string) (int, string, signupView) {
	switch who {
	case "":
	case "console":
		ctx = tenancy.WithConsoleIdentity(tenancy.WithSubject(ctx, "01a2a850-0000-7000-8000-000000000001"))
	default:
		ctx = app.WithRestrictions(context.WithValue(ctx, signupCallerKey{}, who), app.RestrictedSession{Unlinked: true})
	}
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/billing"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if version > 0 {
		req.Header.Set("If-Match", `"`+strconv.Itoa(version)+`"`)
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, req)
	var problem struct{ Type string }
	var view signupView
	if w.Code >= 400 {
		_ = json.Unmarshal(w.Body.Bytes(), &problem)
		return w.Code, problem.Type[strings.LastIndex(problem.Type, "/")+1:], view
	}
	_ = json.Unmarshal(w.Body.Bytes(), &view)
	return w.Code, "", view
}

func signupForm(foundation, plan string, version int) string {
	return `{"version":` + strconv.Itoa(version) + `,"foundationName":"` + foundation + `","planCode":"` + plan + `","modules":["finance"],
 "contact":{"name":"Orang Uji","role":"Kepala sekolah","phone":"+6281234567890"},"units":[{"name":"SD Uji","level":"sd","npsn":"20100001","students":60}]}`
}

func (f *signupFixture) send(t *testing.T, who, form string) signupView {
	t.Helper()
	code, problem, view := f.call(t.Context(), who, "PUT", "/signup", 0, form)
	if code != 200 {
		t.Fatalf("send: %d %s", code, problem)
	}
	return view
}

func wantSignup(t *testing.T, what string, code int, problem string, wantCode int, wantProblem string) {
	t.Helper()
	if code != wantCode || problem != wantProblem {
		t.Fatalf("%s: %d %q, want %d %q", what, code, problem, wantCode, wantProblem)
	}
}

// TestSignupPricesArePublic covers 0052 AC-001.
func TestSignupPricesArePublic(t *testing.T) {
	t.Parallel()
	f := newSignupFixture(t)
	code, problem, view := f.call(t.Context(), "", "GET", "/signup/plans", 0, "")
	wantSignup(t, "prices", code, problem, 200, "")
	if len(view.Items) != 1 || view.Items[0].Code != "terbit" {
		t.Fatalf("published plans: %+v", view.Items)
	}
	code, problem, _ = f.call(t.Context(), "", "GET", "/signup", 0, "")
	if code != 401 {
		t.Fatalf("a request without a session: %d %s", code, problem)
	}
	code, problem, _ = f.call(t.Context(), signupFirst, "PUT", "/signup", 0, signupForm("Yayasan Uji", "khusus", 0))
	wantSignup(t, "an unpublished plan", code, problem, 404, "plan-not-found")
	code, problem, _ = f.call(t.Context(), signupUnverified, "PUT", "/signup", 0, signupForm("Yayasan Uji", "terbit", 0))
	wantSignup(t, "no verified address", code, problem, 409, "email-unverified")
}

func TestSignupClosed(t *testing.T) {
	t.Parallel()
	f := newSignupFixture(t)
	f.exec(t, `DELETE FROM flag.feature_flags WHERE key='billing.self_serve_signup'`)
	code, problem, _ := f.call(t.Context(), "", "GET", "/signup/plans", 0, "")
	wantSignup(t, "prices", code, problem, 404, "signup-closed")
	code, problem, _ = f.call(t.Context(), signupFirst, "PUT", "/signup", 0, signupForm("Yayasan Uji", "terbit", 0))
	wantSignup(t, "a request", code, problem, 404, "signup-closed")
}

// A madrasah diniyah, a learning centre and a course provider may ask as any school. An office teaches nobody (FR-003).
func TestSignupTakesEveryKindOfSchool(t *testing.T) {
	t.Parallel()
	f := newSignupFixture(t)
	levels := []string{"mdt_ula", "mdt_wustha", "mdt_ulya", "pkbm", "lkp"}
	units := make([]string, 0, len(levels))
	for i, level := range levels {
		units = append(units, fmt.Sprintf(`{"name":"Lembaga Uji %d","level":"%s","npsn":"2010000%d","students":60}`, i, level, i))
	}
	form := func(units string) string {
		return strings.Replace(signupForm("Yayasan Uji", "terbit", 0), `{"name":"SD Uji","level":"sd","npsn":"20100001","students":60}`, units, 1)
	}
	if sent := f.send(t, signupFirst, form(strings.Join(units, ","))); len(sent.Units) != len(levels) {
		t.Fatalf("kept %d of %d", len(sent.Units), len(levels))
	}
	if code, _, _ := f.call(t.Context(), signupSecond, "PUT", "/signup", 0, form(`{"name":"Kantor Uji","level":"office","npsn":"20100009","students":60}`)); code != 422 {
		t.Fatalf("an office: %d", code)
	}
}

// TestSignupBelongsToItsSender covers 0052 AC-003 and AC-006.
func TestSignupBelongsToItsSender(t *testing.T) {
	t.Parallel()
	f := newSignupFixture(t)
	first := f.send(t, signupFirst, signupForm("Yayasan Uji", "terbit", 0))
	again := f.send(t, signupFirst, signupEdit(first, "Yayasan Baru"))
	if again.ID != first.ID || again.FoundationName != "Yayasan Baru" || again.Version != 2 || len(again.Units) != 1 {
		t.Fatalf("a changed request: %+v", again)
	}
	code, problem, _ := f.call(t.Context(), signupFirst, "PUT", "/signup", 0, signupEdit(first, "Yayasan Usang"))
	wantSignup(t, "a stale tab", code, problem, 409, "signup-decided")
	code, problem, _ = f.call(t.Context(), signupSecond, "GET", "/signup", 0, "")
	wantSignup(t, "somebody else", code, problem, 404, "not-found")

	pool, err := pgxpool.New(t.Context(), f.appURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	for who, want := range map[string]int{signupFirst: 2, signupSecond: 0, "": 0} {
		var seen int
		err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), `SELECT set_config('billing.applicant',$1,true)`, who); err != nil {
				return err
			}
			if tag, err := tx.Exec(t.Context(), `UPDATE billing.signup SET foundation_name='Diubah' WHERE applicant<>$1`, who); err != nil || tag.RowsAffected() != 0 {
				t.Errorf("%q changed another request: %v", who, err)
			}
			return tx.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM billing.signup)+(SELECT count(*) FROM billing.signup_unit)`).Scan(&seen)
		})
		if err != nil || seen != want {
			t.Errorf("%q sees %d rows, want %d: %v", who, seen, want, err)
		}
	}
	// The sender cannot accept their own request, not even with SQL.
	err = pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `SELECT set_config('billing.applicant',$1,true)`, signupFirst); err != nil {
			return err
		}
		_, err := tx.Exec(t.Context(), `UPDATE billing.signup SET state='accepted'`)
		return err
	})
	if err == nil {
		t.Fatal("the app login accepted a request")
	}
	for range 4 {
		f.call(t.Context(), signupFirst, "POST", "/signup/cancel", 0, "")
		f.send(t, signupFirst, signupForm("Yayasan Uji", "terbit", 0))
	}
	f.call(t.Context(), signupFirst, "POST", "/signup/cancel", 0, "")
	code, problem, _ = f.call(t.Context(), signupFirst, "PUT", "/signup", 0, signupForm("Yayasan Uji", "terbit", 0))
	wantSignup(t, "the sixth request", code, problem, 409, "signup-limit")
}

// TestSignupDecisions covers the queue order (FR-005), 0052 AC-005 and the audit trail (FR-009).
func TestSignupDecisions(t *testing.T) {
	t.Parallel()
	f := newSignupFixture(t)
	foundation := value.NewID()
	seedOrgUnits(t, f.owner, foundation, value.NewID())
	first := f.send(t, signupFirst, signupForm("Yayasan Uji", "terbit", 0))
	second := f.send(t, signupSecond, signupForm("Yayasan Lain", "terbit", 0))
	_, _, list := f.call(t.Context(), "console", "GET", "/console/signups?state=submitted&limit=1", 0, "")
	if len(list.Items) != 1 || list.Items[0].ID != first.ID {
		t.Fatalf("the list: %+v", list)
	}
	accept := func(id string, version int, foundation value.ID) (int, string, signupView) {
		return f.call(t.Context(), "console", "POST", "/console/signups/"+id+"/accept", version, `{"foundationId":"`+foundation.String()+`"}`)
	}
	code, problem, _ := accept(first.ID, 1, value.NewID())
	wantSignup(t, "an unknown foundation", code, problem, 404, "foundation-not-found")
	code, problem, _ = accept(first.ID, 9, foundation)
	wantSignup(t, "a stale version", code, problem, 412, "version-conflict")
	code, problem, view := accept(first.ID, 1, foundation)
	wantSignup(t, "accept", code, problem, 200, "")
	if view.State != "accepted" || view.FoundationID != foundation.String() || view.Contact == nil || view.Contact.Email != "pemohon@example.test" {
		t.Fatalf("accepted: %+v", view)
	}
	code, problem, _ = f.call(t.Context(), signupFirst, "PUT", "/signup", 0, signupForm("Yayasan Uji", "terbit", 0))
	wantSignup(t, "a change after acceptance", code, problem, 409, "signup-accepted")
	code, problem, _ = f.call(t.Context(), signupFirst, "POST", "/signup/cancel", 0, "")
	wantSignup(t, "a cancellation after acceptance", code, problem, 409, "signup-decided")

	decline := "/console/signups/" + second.ID + "/decline"
	code, problem, view = f.call(t.Context(), "console", "POST", decline, 1, `{"reason":"Sekolah ini belum terdaftar"}`)
	wantSignup(t, "decline", code, problem, 200, "")
	if view.State != "declined" || view.Contact != nil {
		t.Fatalf("declined: %+v", view)
	}
	code, problem, _ = f.call(t.Context(), "console", "POST", decline, 2, `{"reason":"Sekolah ini belum terdaftar"}`)
	wantSignup(t, "a second decision", code, problem, 409, "signup-decided")
	_, _, mine := f.call(t.Context(), signupSecond, "GET", "/signup", 0, "")
	if mine.DeclineReason != "Sekolah ini belum terdaftar" {
		t.Fatalf("the sender reads: %+v", mine)
	}
	var left, trail int
	if err := f.owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM billing.signup WHERE id=$1 AND num_nonnulls(note,contact_name,contact_role,contact_phone,contact_email)>0),
 (SELECT count(*) FROM audit.entry WHERE action='billing.signup_review.decide')`, second.ID).Scan(&left, &trail); err != nil {
		t.Fatal(err)
	}
	if left != 0 || trail != 2 {
		t.Fatalf("contact rows left %d, audit entries %d", left, trail)
	}
}

// TestSignupChangeMeetsDecision covers 0052 AC-004: a change and a decision never both count.
func TestSignupChangeMeetsDecision(t *testing.T) {
	t.Parallel()
	f := newSignupFixture(t)
	foundation := value.NewID()
	seedOrgUnits(t, f.owner, foundation, value.NewID())
	for i := range 10 {
		who := strings.Repeat(strconv.Itoa(i), 64)
		sent := f.send(t, who, signupForm("Yayasan Awal", "terbit", 0))
		var changed, decided int
		var wg sync.WaitGroup
		wg.Go(func() {
			changed, _, _ = f.call(t.Context(), who, "PUT", "/signup", 0, signupEdit(sent, "Yayasan Akhir"))
		})
		wg.Go(func() {
			decided, _, _ = f.call(t.Context(), "console", "POST", "/console/signups/"+sent.ID+"/accept", 1, `{"foundationId":"`+foundation.String()+`"}`)
		})
		wg.Wait()
		_, _, now := f.call(t.Context(), who, "GET", "/signup", 0, "")
		wantName, wantState := "Yayasan Akhir", "submitted"
		if decided == 200 {
			wantName, wantState = "Yayasan Awal", "accepted"
		}
		if (changed == 200) == (decided == 200) || now.FoundationName != wantName || now.State != wantState || len(now.Units) != 1 {
			t.Fatalf("change %d, decision %d, request %+v", changed, decided, now)
		}
	}
}

func signupEdit(view signupView, name string) string {
	return `{"signupId":"` + view.ID + `",` + signupForm(name, "terbit", view.Version)[1:]
}

func TestSignupEditNamesTheRequestRead(t *testing.T) {
	t.Parallel()
	f := newSignupFixture(t)
	first := f.send(t, signupFirst, signupForm("Yayasan Awal", "terbit", 0))
	code, problem, _ := f.call(t.Context(), signupFirst, "POST", "/signup/cancel", 0, "")
	wantSignup(t, "cancel", code, problem, 200, "")
	second := f.send(t, signupFirst, signupForm("Yayasan Baru", "terbit", 0))
	code, problem, _ = f.call(t.Context(), signupFirst, "PUT", "/signup", 0, signupEdit(first, "Yayasan Lama"))
	wantSignup(t, "old draft", code, problem, 409, "signup-decided")
	code, problem, got := f.call(t.Context(), signupFirst, "GET", "/signup", 0, "")
	wantSignup(t, "replacement", code, problem, 200, "")
	if got.ID != second.ID || got.Version != second.Version || got.FoundationName != second.FoundationName {
		t.Fatal("stale edit changed the replacement request")
	}
}
