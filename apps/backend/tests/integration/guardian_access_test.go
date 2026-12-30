//go:build integration

package integration

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	clerksdk "github.com/clerk/clerk-sdk-go/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/communication"
)

const familyPIN = "739214"

// signIn plays Clerk: it signs real session tokens, knows each identity's verified address and keeps the invitation links.
type signIn struct {
	auth.UnavailableIdentity
	key   *rsa.PrivateKey
	keys  auth.SessionKeys
	mu    sync.Mutex
	email map[string]string
	links []string
}

func newSignIn(t *testing.T) *signIn {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	set, _ := json.Marshal(map[string]any{"keys": []map[string]string{{"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "test",
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())}}})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(set)
	}))
	t.Cleanup(srv.Close)
	// The SDK remembers keys by address and secret, and a finished test's port is soon used again: each test needs its own secret.
	return &signIn{key: key, email: map[string]string{}, keys: clerksdk.NewBackend(&clerksdk.BackendConfig{URL: new(srv.URL), Key: new(value.NewID().String())})}
}

func (s *signIn) CreateInvitation(_ context.Context, _, link string, _ int) (auth.ClerkInvitation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.links = append(s.links, link)
	return auth.ClerkInvitation{ID: "inv", URL: "https://clerk.test.invalid/ticket"}, nil
}

func (s *signIn) PrimaryVerifiedEmail(_ context.Context, user string) (string, error) {
	if e := s.email[user]; e != "" {
		return e, nil
	}
	return "", auth.ErrEmailUnverified
}

func (s *signIn) token(t *testing.T, user string) string {
	t.Helper()
	part := func(v any) string { raw, _ := json.Marshal(v); return base64.RawURLEncoding.EncodeToString(raw) }
	now := time.Now()
	body := part(map[string]string{"alg": "RS256", "typ": "JWT", "kid": "test"}) + "." + part(map[string]any{
		"iss": "https://clerk.test.invalid", "sub": user, "sid": "sess", "fva": []int{0, 0},
		"iat": now.Unix(), "nbf": now.Add(-time.Minute).Unix(), "exp": now.Add(time.Hour).Unix()})
	digest := sha256.Sum256([]byte(body))
	sig, err := rsa.SignPKCS1v15(rand.Reader, s.key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return body + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// familyWorld adds verified guardians with a PIN and consent to a school, and a door for people who sign in themselves.
type familyWorld struct {
	*savingsWorld
	foundation, notice, purpose value.ID
	idp                         *signIn
	door                        http.Handler
	families                    tenancy.FamilyResolver
	guardians                   map[string]value.ID // by child
	operators                   map[value.ID]string // by unit
}

func newFamilyWorld(t *testing.T, also ...string) *familyWorld {
	t.Helper()
	w := &familyWorld{savingsWorld: savingsWorldOn(t, nil, also...), idp: newSignIn(t), notice: value.NewID(), purpose: value.NewID(), guardians: map[string]value.ID{}}
	w.operators = map[value.ID]string{w.unit: w.subjects["operator"]}
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT i.foundation_id FROM org.unit u JOIN org.institution i ON i.id=u.institution_id WHERE u.id=$1`, w.unit).Scan(&w.foundation); err != nil {
		t.Fatal(err)
	}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('access.family_portal',$1,true)`, w.unit)
	w.exec(`INSERT INTO privacy.notice(id,foundation_id,version,effective_from,title,body,published_by,submission_key) VALUES($1,$2,1,'2026-07-01','Pemberitahuan',repeat('x',100),'system','n')`, w.notice, w.foundation)
	w.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES($1,$2,'mobile_view','Melihat data anak','Wali melihat data anaknya','p')`, w.purpose, w.foundation)
	w.openDoor()
	return w
}

// openDoor starts an API instance that people sign in to themselves.
func (w *familyWorld) openDoor() {
	t := w.t
	t.Helper()
	mods := make([]fx.Option, 0, len(servingModules)+4)
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	cfg := testConfig(w.db.AppURL)
	cfg.ClerkSecretKey = "not-a-real-key"
	cfg.PrivacyEnabled, cfg.PrivacyConsentEnabled = true, true
	a := fx.New(append(mods, app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), modules.BindRelations,
		fx.Replace(fx.Annotate(w.clock, fx.As(new(value.Clock)))),
		fx.Provide(func() auth.IdentityProvider { return w.idp }, func() auth.SessionKeys { return w.idp.keys }, func() communication.Files { return w.files }),
		app.OnFirstUse, app.Handler(&w.door), fx.Populate(&w.families))...)
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(t.Context())), nil })
}

// guardian registers a guardian of child through the operations, up to a set PIN, verified authority and consent.
func (w *familyWorld) guardian(child string, unit value.ID) value.ID {
	w.t.Helper()
	student := w.students[child]
	g := w.must(w.call(w.operators[unit], "POST", "/people/guardians", fmt.Sprintf(`{"fullName":"Wali %s","phone":"+62812%08d","link":{"studentId":"%s","relationship":"mother","isPrimary":true}}`, child, len(w.guardians)+1, student), tenancy.Header, unit.String()), 201)
	id := w.id(g)
	link := g["links"].([]any)[0].(map[string]any)
	w.must(w.call(w.operators[unit], "POST", "/people/guardians/"+id.String()+"/pin", fmt.Sprintf(`{"pin":"%s","pinConfirmation":"%s"}`, familyPIN, familyPIN), tenancy.Header, unit.String()), 200)
	w.authority(link, unit)
	w.consent(child, id, unit, "given")
	w.guardians[child] = id
	return id
}

func (w *familyWorld) authority(link map[string]any, unit value.ID) {
	w.t.Helper()
	w.must(w.call(w.operators[unit], "PATCH", "/people/guardian-links/"+fmt.Sprint(link["id"]), `{"authority":{"basis":"parental_authority","document":"birth_certificate","seenOn":"2027-01-05","validFrom":"2026-07-13"}}`,
		tenancy.Header, unit.String(), "If-Match", fmt.Sprintf(`"%v"`, link["version"])), 200)
}

func (w *familyWorld) consent(child string, guardian, unit value.ID, decision string) {
	w.t.Helper()
	w.exec(`INSERT INTO privacy.consent_decision(id,unit_id,student_id,guardian_id,authority_id,purpose_id,notice_id,controller_ref,processor_ref,decision,evidence,decided_on,recorded_by,submission_key)
 SELECT $1,$2,$3,$4,a.id,$5,$6,$1,$1,$7,'witnessed_in_person','2027-02-01','operator',$8 FROM people.guardian_link l JOIN people.guardian_authority a ON a.link_id=l.id
 WHERE l.student_id=$3 AND l.guardian_id=$4 ORDER BY a.revision DESC LIMIT 1`, value.NewID(), unit, w.students[child], guardian, w.purpose, w.notice, decision, value.NewID().String())
}

// as sends a request with user's own session, the way a phone does.
func (w *familyWorld) as(user, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	req := httptest.NewRequestWithContext(w.t.Context(), method, "/api/v1"+path, strings.NewReader(body))
	req.RemoteAddr = fmt.Sprintf("10.%d.%d.%d:9", len(w.idp.links), time.Now().UnixMicro()%250, time.Now().UnixNano()%250)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", value.NewID().String())
	if user != "" {
		req.Header.Set("Authorization", "Bearer "+w.idp.token(w.t, user))
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	w.door.ServeHTTP(rec, req)
	return rec
}

// operator uses the unit operator's own session: only the door has an identity provider to send invitations with.
func (w *familyWorld) operator(method, path, body string, unit value.ID) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.operators[unit], method, path, body, tenancy.Header, unit.String())
}

func (w *familyWorld) invite(guardian value.ID, email string, unit value.ID) string {
	w.t.Helper()
	rec := w.operator("POST", "/auth/guardian-invitations", fmt.Sprintf(`{"guardianId":"%s","email":"%s"}`, guardian, email), unit)
	w.must(rec, 201)
	link, err := url.Parse(w.idp.links[len(w.idp.links)-1])
	if err != nil || link.Path != "/undangan-wali" {
		w.t.Fatalf("invitation link %v %v", link, err)
	}
	return strings.TrimPrefix(link.Fragment, "token=")
}

func (w *familyWorld) accept(user, token, pin string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "POST", "/auth/guardian-invitations/accept", fmt.Sprintf(`{"token":"%s","pin":"%s"}`, token, pin))
}

func (w *familyWorld) sees(user string) []string {
	w.t.Helper()
	items := rows(w.must(w.as(user, "GET", "/access/my-children", ""), 200), "items")
	out := make([]string, 0, len(items))
	for _, c := range items {
		out = append(out, fmt.Sprint(c["fullName"]))
	}
	slices.Sort(out)
	return out
}

func (w *familyWorld) join(user, child string) {
	w.t.Helper()
	w.idp.email[user] = user + "@example.test"
	w.must(w.accept(user, w.invite(w.guardian(child, w.unit), user+"@example.test", w.unit), familyPIN), 200)
}

func wantProblem(t *testing.T, rec *httptest.ResponseRecorder, status int, slug string) {
	t.Helper()
	if rec.Code != status || !strings.Contains(rec.Body.String(), "/problems/"+slug+`"`) {
		t.Errorf("status %d, want %d %s: %s", rec.Code, status, slug, rec.Body)
	}
}

func (w *familyWorld) account(user string) string {
	w.t.Helper()
	return w.must(w.as(user, "GET", "/auth/me", ""), 200)["account"].(map[string]any)["id"].(string)
}

// resolves reports whether a request of user about child passes the kernel's question.
func (w *familyWorld) resolves(user, child string) bool {
	w.t.Helper()
	_, err := w.families.ResolveChild(w.t.Context(), w.account(user), w.students[child])
	if err != nil && !errors.Is(err, tenancy.ErrForbidden) {
		w.t.Fatal(err)
	}
	return err == nil
}

// AC-001 to AC-003: what an invitation needs, and what a link alone cannot do.
func TestGuardianInvitation(t *testing.T) {
	t.Parallel()
	w := newFamilyWorld(t)
	bare := w.must(w.call(w.subjects["operator"], "POST", "/people/guardians", fmt.Sprintf(`{"fullName":"Wali baru","phone":"+628129999999","link":{"studentId":"%s","relationship":"father","isPrimary":false}}`, w.students["a1"])), 201)
	id := w.id(bare)
	ask := func() *httptest.ResponseRecorder {
		return w.operator("POST", "/auth/guardian-invitations", fmt.Sprintf(`{"guardianId":"%s","email":"wali@example.test"}`, id), w.unit)
	}
	wantProblem(t, ask(), 422, "guardian-pin-missing")
	w.must(w.call(w.subjects["operator"], "POST", "/people/guardians/"+id.String()+"/pin", fmt.Sprintf(`{"pin":"%s","pinConfirmation":"%s"}`, familyPIN, familyPIN)), 200)
	wantProblem(t, ask(), 422, "guardian-has-no-visible-child")
	w.authority(bare["links"].([]any)[0].(map[string]any), w.unit)
	wantProblem(t, ask(), 422, "guardian-has-no-visible-child")
	w.consent("a1", id, w.unit, "given")
	wantProblem(t, w.as(w.subjects["treasurer"], "POST", "/auth/guardian-invitations", fmt.Sprintf(`{"guardianId":"%s","email":"wali@example.test"}`, id), tenancy.Header, w.unit.String()), 403, "forbidden")

	first := w.invite(id, "wali@example.test", w.unit)
	token := w.invite(id, "Wali@Example.test", w.unit)
	w.idp.email["wali"], w.idp.email["asing"] = "wali@example.test", "asing@example.test"
	wantProblem(t, w.accept("wali", first, familyPIN), 409, "invitation-revoked")
	wantProblem(t, w.accept("asing", token, familyPIN), 403, "invitation-email-mismatch")
	wantProblem(t, w.accept("tanpa-email", token, familyPIN), 403, "invitation-email-mismatch")
	w.exec(`UPDATE auth.guardian_invitation SET expires_at=expires_at-interval '90 days' WHERE status='pending'`)
	wantProblem(t, w.accept("wali", token, familyPIN), 409, "invitation-expired")
	w.exec(`UPDATE auth.guardian_invitation SET expires_at=expires_at+interval '90 days' WHERE status='pending'`)
	wantProblem(t, w.accept("wali", token, "000001"), 422, "pin-incorrect")
	if rec := w.accept("", token, familyPIN); rec.Code != 401 {
		t.Errorf("no session: %d", rec.Code)
	}
	if me := w.must(w.as("wali", "GET", "/auth/me", ""), 200); me["linked"] != false {
		t.Errorf("a refused acceptance made an account: %v", me)
	}
	for _, who := range []string{"", "wali"} { // before signing in, and signed in without an account yet
		if p := w.must(w.as(who, "POST", "/auth/guardian-invitations/inspect", "", "X-Invitation-Token", token), 200); p["status"] != "pending" || strings.Contains(fmt.Sprint(p), "Wali baru") {
			t.Errorf("preview for %q: %v", who, p)
		}
	}
	got := w.must(w.accept("wali", token, familyPIN), 200)["account"].(map[string]any)
	if got["kind"] != "guardian" {
		t.Errorf("account %v", got)
	}
	w.must(w.accept("wali", token, "000000"), 200) // a repeated acceptance answers the same and asks nothing again
	wantProblem(t, w.accept("asing", token, familyPIN), 409, "invitation-used")
	wantProblem(t, ask(), 409, "guardian-has-account")
	if s := w.sees("wali"); !slices.Equal(s, []string{"Siswa a1"}) {
		t.Errorf("sees %v", s)
	}
	var stored int
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM auth.guardian_invitation i WHERE i::text ILIKE '%wali@example%')+(SELECT count(*) FROM audit.entry e WHERE e::text ILIKE '%wali@example%')`).Scan(&stored); err != nil || stored != 0 {
		t.Errorf("address stored %d times, %v", stored, err)
	}
	var trail []string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT array_agg(actor_kind||' '||action ORDER BY occurred_at,id) FROM audit.entry WHERE action LIKE 'auth.guardian%'`).Scan(&trail); err != nil ||
		!slices.Equal(trail, []string{"staff auth.guardian_invitation.create", "staff auth.guardian_invitation.create", "guardian auth.guardian_account_link.create"}) {
		t.Errorf("audited %v, %v", trail, err)
	}

	// A teacher whose child attends keeps the staff account and its roles.
	teacher := w.subjects["homeroom_a"]
	w.idp.email[teacher] = "guru@example.test"
	w.must(w.accept(teacher, w.invite(w.guardian("b1", w.unit), "guru@example.test", w.unit), familyPIN), 200)
	if s := w.sees(teacher); !slices.Equal(s, []string{"Siswa b1"}) {
		t.Errorf("teacher sees as guardian %v", s)
	}
	w.must(w.as(teacher, "GET", "/finance/savings/accounts/"+w.accounts["a1"].String(), "", tenancy.Header, w.unit.String()), 200)
	w.must(w.as(teacher, "GET", "/finance/savings/accounts/"+w.accounts["b1"].String(), "", tenancy.Header, w.unit.String()), 404)

	// One account is one guardian here, and an account of another foundation stays there.
	other := w.invite(w.guardian("a2", w.unit), "wali@example.test", w.unit)
	wantProblem(t, w.accept("wali", other, familyPIN), 409, "account-linked-to-other-guardian")
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES($1,'jauh','guardian',$2)`, value.NewID(), value.NewID())
	w.idp.email["jauh"] = "jauh@example.test"
	far := w.invite(w.guardians["a2"], "jauh@example.test", w.unit)
	wantProblem(t, w.accept("jauh", far, familyPIN), 409, "account-in-other-foundation")
	for range 5 {
		w.accept("wali2", far, "111111")
	}
	w.idp.email["jauh2"] = "jauh@example.test"
	for i := range 5 {
		if rec := w.accept("jauh2", far, "111112"); i == 4 {
			wantProblem(t, rec, 422, "pin-locked")
		}
	}
	wantProblem(t, w.accept("jauh2", far, familyPIN), 422, "pin-locked")
}

func TestGuardianCannotReviewGatewayEvidence(t *testing.T) {
	t.Parallel()
	w := newFamilyWorld(t)
	w.join("ibu", "a1")
	if !w.resolves("ibu", "a1") {
		t.Fatal("expected a linked guardian")
	}
	const path = "/finance/gateway-reconciliations"
	for _, suffix := range []string{"", "?history=true"} {
		wantProblem(t, w.as("ibu", "GET", path+suffix, "", tenancy.Header, w.unit.String()), 403, "no-membership")
	}
	wantProblem(t, w.as("ibu", "POST", path+"/retry", `{"day":"2026-12-10"}`, tenancy.Header, w.unit.String()), 403, "no-membership")
}

// AC-004 to AC-006: who is seen, and that every way of ending access works at the next request.
func TestGuardianSeesOnlyOwnChildrenUntilRevoked(t *testing.T) {
	t.Parallel()
	w := newFamilyWorld(t)
	w.join("ibu", "a1")
	w.join("lain", "b1")
	if !w.resolves("ibu", "a1") || w.resolves("ibu", "b1") || w.resolves("lain", "a1") {
		t.Fatal("a guardian sees another family")
	}
	for _, child := range []value.ID{w.students["b1"], value.NewID()} {
		if _, err := w.families.ResolveChild(t.Context(), w.account("ibu"), child); !errors.Is(err, tenancy.ErrForbidden) {
			t.Errorf("unknown or foreign child: %v", err)
		}
	}
	if _, err := w.families.ResolveChild(t.Context(), w.subjects["treasurer"], w.students["a1"]); !errors.Is(err, tenancy.ErrForbidden) {
		t.Errorf("staff opened a family scope: %v", err)
	}

	gone := func(how string) {
		t.Helper()
		if w.resolves("ibu", "a1") || len(w.sees("ibu")) != 0 {
			t.Errorf("%s: access goes on", how)
		}
	}
	back := func(how string) {
		t.Helper()
		if !w.resolves("ibu", "a1") {
			t.Fatalf("%s: access did not return", how)
		}
	}
	ibu := w.guardians["a1"]
	w.consent("a1", ibu, w.unit, "withdrawn")
	gone("consent withdrawn")
	w.consent("a1", ibu, w.unit, "given")
	back("consent given again")

	link := func() map[string]any {
		return w.must(w.call(w.subjects["operator"], "GET", "/people/guardians/"+ibu.String(), ""), 200)["links"].([]any)[0].(map[string]any)
	}
	l := link()
	w.must(w.call(w.subjects["operator"], "PATCH", "/people/guardian-links/"+fmt.Sprint(l["id"]), `{"revokeAuthority":true}`, "If-Match", fmt.Sprintf(`"%v"`, l["version"])), 200)
	gone("authority revoked")
	w.authority(link(), w.unit)
	gone("new authority without a new answer")
	w.consent("a1", ibu, w.unit, "given")
	back("consent under the new authority")

	w.exec(`UPDATE auth.account SET status='deactivated',deactivated_at=now() WHERE clerk_user_id='ibu'`)
	var id value.ID
	_ = w.db.Owner.QueryRow(t.Context(), `SELECT id FROM auth.account WHERE clerk_user_id='ibu'`).Scan(&id)
	if _, err := w.families.ResolveChild(t.Context(), id.String(), w.students["a1"]); !errors.Is(err, tenancy.ErrForbidden) {
		t.Errorf("deactivated account: %v", err)
	}
	w.exec(`UPDATE auth.account SET status='active',deactivated_at=NULL WHERE clerk_user_id='ibu'`)

	access := w.must(w.operator("GET", "/auth/guardian-access/"+ibu.String(), "", w.unit), 200)
	linkID := access["link"].(map[string]any)["id"]
	w.must(w.operator("POST", fmt.Sprintf("/auth/guardian-access/%v/revoke", linkID), "", w.unit), 200)
	gone("account link ended")
	if w.must(w.operator("GET", "/auth/guardian-access/"+ibu.String(), "", w.unit), 200)["link"] != nil {
		t.Error("ended link still shown")
	}

	other := w.must(w.operator("GET", "/people/guardians/"+w.guardians["b1"].String(), "", w.unit), 200)["links"].([]any)[0].(map[string]any)
	w.must(w.call(w.subjects["operator"], "POST", fmt.Sprintf("/people/guardian-links/%v/end", other["id"]), `{"reason":"Salah hubungkan"}`, "If-Match", fmt.Sprintf(`"%v"`, other["version"])), 200)
	if w.resolves("lain", "b1") || len(w.sees("lain")) != 0 {
		t.Error("family link ended: access goes on")
	}

	// AC-007: a guardian's session opens no staff operation, with or without a unit header.
	for _, path := range []string{"/people/students", "/finance/savings/accounts", "/access/me/access", "/people/guardians"} {
		wantProblem(t, w.as("lain", "GET", path, "", tenancy.Header, w.unit.String()), 403, "no-membership")
	}
}

// AC-006: each unit of a foundation decides about its own children.
func TestGuardianAcrossUnits(t *testing.T) {
	t.Parallel()
	w := newFamilyWorld(t)
	second := value.NewID()
	w.exec(`INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,'mts',institution_id,'mts' FROM org.unit WHERE id=$2`, second, w.unit)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT gen_random_uuid(),agreement_id,$1,module,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2`, second, w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('access.family_portal',$1,true)`, second)
	w.exec(`INSERT INTO access.membership(unit_id,subject,read_only) VALUES ($1,'operator',false)`, second)
	w.exec(`INSERT INTO access.membership_role(unit_id,subject,role) VALUES ($1,'operator','operator')`, second)
	staff := w.id(w.must(w.call("operator", "POST", "/people/staff", `{"fullName":"Operator dua","gender":"female","assignment":{"position":"operator","startsOn":"2026-07-13"}}`, tenancy.Header, second.String()), 201))
	account := value.NewID()
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1::uuid,$1::uuid::text,'staff',$2,$3)`, account, staff, w.foundation)
	w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)`, second, account, w.foundation)
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'operator')`, second, account)
	w.operators[second] = account.String()
	w.students["kakak"] = w.id(w.must(w.call(w.operators[second], "POST", "/people/students", `{"fullName":"Siswa kakak","nis":"9","gender":"male","birthDate":"2010-03-04","admission":{"kind":"new"}}`, tenancy.Header, second.String()), 201))

	w.join("ibu", "a1")
	there := w.guardian("kakak", second)
	if s := w.sees("ibu"); !slices.Equal(s, []string{"Siswa a1"}) || w.resolves("ibu", "kakak") {
		t.Errorf("a unit that linked nobody shows %v", s)
	}
	w.must(w.accept("ibu", w.invite(there, "ibu@example.test", second), familyPIN), 200)
	if s := w.sees("ibu"); !slices.Equal(s, []string{"Siswa a1", "Siswa kakak"}) || !w.resolves("ibu", "kakak") {
		t.Errorf("sees %v, want both", s)
	}
	// 0005 AC-006: two children in two schools open no third one in either.
	if w.resolves("ibu", "a2") || w.resolves("ibu", "b1") {
		t.Error("a guardian of two children resolves a third")
	}
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='access.family_portal' AND unit_id=$1`, second)
	if s := w.sees("ibu"); !slices.Equal(s, []string{"Siswa a1"}) {
		t.Error("closed portal still lists the child on the same server")
	}
	if w.resolves("ibu", "kakak") {
		t.Error("closed portal still resolves the child on the same server")
	}
}

// FR-003: a parent who joins the staff keeps one account and the link to their child.
func TestGuardianJoinsTheStaff(t *testing.T) {
	t.Parallel()
	w := newFamilyWorld(t)
	w.join("ibu", "a1")
	account := w.account("ibu")
	staff := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/staff", `{"fullName":"Guru baru","gender":"female","assignment":{"position":"teacher","startsOn":"2026-07-13"}}`), 201))
	w.must(w.operator("POST", "/auth/invitations", fmt.Sprintf(`{"staffId":"%s","email":"ibu@example.test","roles":["teacher"]}`, staff), w.unit), 201)
	_, token, _ := strings.Cut(w.idp.links[len(w.idp.links)-1], "token=")
	got := w.must(w.as("ibu", "POST", "/auth/invitations/accept", fmt.Sprintf(`{"token":"%s"}`, token)), 200)["account"].(map[string]any)
	if got["id"] != account || got["kind"] != "staff" {
		t.Errorf("account %v, want the same one as staff", got)
	}
	if s := w.sees("ibu"); !slices.Equal(s, []string{"Siswa a1"}) || !w.resolves("ibu", "a1") {
		t.Errorf("sees %v after joining the staff", s)
	}
	w.must(w.as("ibu", "GET", "/access/me/access", "", tenancy.Header, w.unit.String()), 200)
}

// AC-008: the family role reads nothing a migration did not give it, and never leaks into the next transaction.
func TestFamilyRoleStartsWithNothing(t *testing.T) {
	t.Parallel()
	w := newFamilyWorld(t)
	w.join("ibu", "a1")
	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	scope := tenancy.Scope{Subject: "x", Unit: w.unit, Foundation: w.foundation, Child: w.students["a1"], Guardian: w.guardians["a1"], Write: true}
	ctx := tenancy.With(t.Context(), scope)
	for _, sql := range []string{
		"SELECT * FROM people.guardian", "SELECT * FROM people.guardian_pin", "SELECT * FROM access.membership", "SELECT * FROM auth.account",
		"SELECT * FROM privacy.consent_decision", "SELECT * FROM audit.entry", "SELECT * FROM people.staff", "UPDATE people.student SET full_name='x'",
		"SELECT nik_ciphertext FROM people.student", "DELETE FROM people.student",
	} {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, sql)
			return err
		})
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("%s: %v, want permission denied", sql, err)
		}
	}
	var user, unit string
	if err := pool.QueryRow(t.Context(), "SELECT current_user::text,coalesce(current_setting('app.family_unit_id',true),'')").Scan(&user, &unit); err != nil || user == "cendekia_family" || unit != "" {
		t.Errorf("after the transaction: %s %q %v", user, unit, err)
	}
}
