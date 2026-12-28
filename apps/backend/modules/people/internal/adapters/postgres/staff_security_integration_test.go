//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// staffAPI is the people routes over real Postgres, with the caller's unit and subject switchable between calls.
type staffAPI struct {
	verifier org.OfficialVerifier
	people   people.Service
	evidence people.EvidenceRegistry
	t        *testing.T
	d        *testpg.Database
	mux      *http.ServeMux
	mu       sync.Mutex
	unit     value.ID
	subject  string
	Trail    *staffTrail
	Foundry  value.ID
	cfg      config.Config
	Peers    []org.TransferUnit
}

func newStaffAPI(t *testing.T, unit value.ID) *staffAPI { return newPeopleAPI(t, unit, false) }
func newPeopleAPI(t *testing.T, unit value.ID, guardians bool) *staffAPI {
	t.Helper()
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 8, PeoplePINPepperV1: randomKey(), PeopleDigestKey: randomKey(), PeopleEncryptionKeyV1: randomKey()}
	log := slog.New(slog.DiscardHandler)
	pg.Migrate(t, d.OwnerURL, people.Module)
	cfg.DatabaseURL = d.AppURL
	a := &staffAPI{t: t, d: d, unit: unit, subject: "operator", Trail: &staffTrail{}, Foundry: value.NewID(), cfg: cfg}
	var routes app.RoutesIn
	instance := fx.New(app.Kernel(t.Context(), cfg, log), people.Module, fx.Populate(&routes, &a.people, &a.evidence, &a.verifier),
		fx.Provide(func() access.Service { return operator{id: value.NewID()} }, func() entitlement.Service {
			if guardians {
				return familyQuota{}
			}
			return quota{}
		},
			func() audit.Service {
				if guardians {
					return guardianTrail{a.Trail}
				}
				return a.Trail
			}, func() org.TransferDirectory { return transferUnits{api: a} }, func() org.Service { return transferUnits{api: a} }))
	if err := instance.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	a.mux = http.NewServeMux()
	api := humago.New(a.mux, huma.DefaultConfig("staff security", "1"))
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) { next(huma.WithContext(c, a.ctx())) })
	for _, r := range routes.All {
		if r.Module == people.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	return a
}

func (a *staffAPI) as(unit value.ID, subject string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.unit, a.subject = unit, subject
}

func (a *staffAPI) ctx() context.Context {
	a.mu.Lock()
	defer a.mu.Unlock()
	ctx := t0(a.t)
	if a.subject != "" {
		ctx = tenancy.WithSubject(ctx, a.subject)
	}
	return tenancy.With(ctx, tenancy.Scope{Unit: a.unit, Foundation: a.Foundry, Subject: a.subject, Write: true})
}

func t0(t *testing.T) context.Context { return t.Context() }

func (a *staffAPI) do(method, path, key, ifMatch, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(a.ctx(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	a.mux.ServeHTTP(w, req)
	return w
}

// post sends a POST with a fresh idempotency key.
func (a *staffAPI) post(path, body string) *httptest.ResponseRecorder {
	return a.do("POST", path, value.NewID().String(), "", body)
}

func (a *staffAPI) want(w *httptest.ResponseRecorder, status int, slug string) {
	a.t.Helper()
	if w.Code != status || !strings.Contains(w.Body.String(), slug) {
		a.t.Fatalf("got %d %s, want %d %q", w.Code, w.Body.String(), status, slug)
	}
}

func (a *staffAPI) createStaff(body string) (id value.ID, assignment value.ID) {
	a.t.Helper()
	w := a.post("/staff", body)
	a.want(w, 201, "")
	var out struct {
		ID          value.ID `json:"id"`
		Assignments []struct {
			ID value.ID `json:"id"`
		} `json:"assignments"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		a.t.Fatal(err)
	}
	return out.ID, out.Assignments[0].ID
}

func nuptk(n int) string { return fmt.Sprintf("%016d", 2_000_000_000_000_000+n) }

func staffBody(n int) string {
	return fmt.Sprintf(`{"fullName":"Guru %d","gender":"male","nuptk":%q,"assignment":{"position":"teacher","startsOn":"2026-07-01"}}`, n, nuptk(n))
}

// HIGH 1: every match attempt, hit or miss, counts toward a per-subject and a per-unit limit, even under concurrency.
func TestStaffMatchIsThrottled(t *testing.T) {
	t.Parallel()
	mi := value.NewID()
	a := newStaffAPI(t, mi)
	miss := func() int {
		return a.post("/staff/match", `{"nuptk":"9999999999999999"}`).Code
	}
	a.createStaff(staffBody(1))
	for i := 0; i < 30; i++ {
		if c := miss(); c != 404 {
			t.Fatalf("miss %d: status %d", i, c)
		}
	}
	a.want(a.post("/staff/match", `{"nuptk":"9999999999999999"}`), 429, "rate-limited")
	a.want(a.post("/staff/match", fmt.Sprintf(`{"nuptk":%q}`, nuptk(1))), 429, "rate-limited")

	// Concurrent requests cannot overshoot the limit.
	a.as(mi, "racer")
	var wg sync.WaitGroup
	codes := make(chan int, 60)
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- miss()
		}()
	}
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for c := range codes {
		counts[c]++
	}
	if counts[404] != 30 || counts[429] != 30 {
		t.Fatalf("60 concurrent misses gave %v, want 30 x 404 and 30 x 429", counts)
	}

	// Many subjects of one unit share a per-unit limit.
	for s := 0; s < 7; s++ {
		a.as(mi, fmt.Sprintf("clerk-%d", s))
		for i := 0; i < 30; i++ {
			_ = miss()
		}
	}
	a.as(mi, "clerk-new")
	a.want(a.post("/staff/match", `{"nuptk":"9999999999999999"}`), 429, "rate-limited")
	// Another unit is unaffected.
	a.as(value.NewID(), "operator")
	a.want(a.post("/staff/match", `{"nuptk":"9999999999999999"}`), 404, "no-staff-match")
}

// HIGH 2: a match is a sensitive read; when it cannot be recorded, nothing is returned or stored.
func TestStaffMatchIsAudited(t *testing.T) {
	t.Parallel()
	mi, mts := value.NewID(), value.NewID()
	a := newStaffAPI(t, mi)
	id, _ := a.createStaff(staffBody(1))
	a.as(mts, "operator")

	a.Trail.readFail = true
	a.want(a.post("/staff/match", fmt.Sprintf(`{"nuptk":%q}`, nuptk(1))), 503, "audit-unavailable")
	var n int
	if err := a.d.Owner.QueryRow(t.Context(), "SELECT count(*) FROM people.staff_match").Scan(&n); err != nil || n != 0 {
		t.Fatalf("a failed audit left %d tokens (%v)", n, err)
	}
	a.Trail.readFail = false
	a.want(a.post("/staff/match", fmt.Sprintf(`{"nuptk":%q}`, nuptk(1))), 200, "matchToken")
	if len(a.Trail.reads) != 1 {
		t.Fatalf("%d reads recorded, want 1", len(a.Trail.reads))
	}
	r := a.Trail.reads[0]
	if r.Operation != "matchStaff" || r.TargetType != "people.staff" || len(r.TargetIDs) != 1 || r.TargetIDs[0] != id {
		t.Fatalf("read %+v", r)
	}
}

// MEDIUM-HIGH 3: failed creates and updates count against the same limit as matches.
func TestStaffExistsOracleIsThrottled(t *testing.T) {
	t.Parallel()
	mi, mts := value.NewID(), value.NewID()
	a := newStaffAPI(t, mi)
	a.createStaff(staffBody(1))
	own, _ := a.createStaff(staffBody(2))
	taken := staffBody(1)
	for i := 0; i < 15; i++ {
		a.want(a.post("/staff", taken), 409, "staff-exists")
	}
	// An update that collides is a failure as well.
	for i := 0; i < 15; i++ {
		a.want(a.do("PATCH", "/staff/"+own.String(), "", `"1"`, fmt.Sprintf(`{"nuptk":%q}`, nuptk(1))), 409, "staff-exists")
	}
	a.want(a.do("PATCH", "/staff/"+own.String(), "", `"1"`, fmt.Sprintf(`{"nuptk":%q}`, nuptk(1))), 429, "rate-limited")
	a.want(a.post("/staff/match", `{"nuptk":"9999999999999999"}`), 429, "rate-limited")
	// Ordinary creates that do not collide never count.
	a.as(mts, "other")
	for i := 10; i < 20; i++ {
		a.createStaff(staffBody(i))
	}
}

// MEDIUM 4: an ended assignment no longer reads or edits shared identity fields.
func TestStaffEndedAssignmentLosesAccess(t *testing.T) {
	t.Parallel()
	mi := value.NewID()
	a := newStaffAPI(t, mi)
	id, assignment := a.createStaff(staffBody(1))
	a.want(a.do("GET", "/staff/"+id.String(), "", "", ""), 200, "")
	a.want(a.do("POST", "/staff-assignments/"+assignment.String()+"/end", "", `"1"`, `{"endsOn":"2026-08-01"}`), 200, "")
	a.want(a.do("GET", "/staff/"+id.String(), "", "", ""), 404, "not-found")
	a.want(a.do("PATCH", "/staff/"+id.String(), "", `"1"`, `{"email":"x@example.test"}`), 404, "not-found")
	// The unit's list still shows ended staff on request, without contact details.
	l := a.do("GET", "/staff?includeEnded=true", "", "", "")
	a.want(l, 200, "Guru 1")
	if strings.Contains(l.Body.String(), "@") {
		t.Fatal("list carries contact details")
	}
}

// MEDIUM 5 and 6: NIK and phone are stored encrypted and bound to the staff row's registering unit.
func TestStaffSealedFields(t *testing.T) {
	t.Parallel()
	mi, mts := value.NewID(), value.NewID()
	a := newStaffAPI(t, mi)
	id, _ := a.createStaff(`{"fullName":"Rina Susanti","gender":"female","nik":"3201010101010001","phone":"+6281234567890","assignment":{"position":"teacher","startsOn":"2026-07-01"}}`)
	var plain int
	if err := a.d.Owner.QueryRow(t.Context(), `SELECT count(*) FROM people.staff WHERE position('81234567890' in encode(phone_ciphertext, 'escape')) > 0
	 OR phone_ciphertext IS NULL OR phone_digest IS NULL`).Scan(&plain); err != nil || plain != 0 {
		t.Fatalf("phone is not sealed (%d, %v)", plain, err)
	}
	got := a.do("GET", "/staff/"+id.String(), "", "", "")
	a.want(got, 200, "+6281234567890")

	// The MTs gets an assignment by match, then edits the NIK and phone; both stay bound to the MI that registered them.
	a.as(mts, "operator")
	m := a.post("/staff/match", `{"nik":"3201010101010001"}`)
	a.want(m, 200, "matchToken")
	var tok struct {
		MatchToken string `json:"matchToken"`
	}
	if err := json.Unmarshal(m.Body.Bytes(), &tok); err != nil {
		t.Fatal(err)
	}
	a.want(a.post("/staff-assignments", fmt.Sprintf(`{"matchToken":%q,"position":"teacher","startsOn":"2026-07-01"}`, tok.MatchToken)), 201, "")
	a.want(a.do("PATCH", "/staff/"+id.String(), "", `"1"`, `{"nik":"3201010101010002","phone":"+6281234567899"}`), 200, "")
	var cipherNIK, cipherPhone []byte
	var registrar value.ID
	if err := a.d.Owner.QueryRow(t.Context(), `SELECT nik_ciphertext, phone_ciphertext, unit_id FROM people.staff WHERE id = $1`, id).Scan(&cipherNIK, &cipherPhone, &registrar); err != nil {
		t.Fatal(err)
	}
	if registrar != mi {
		t.Fatalf("registering unit %v, want %v", registrar, mi)
	}
	v, err := postgres.NewVault(a.cfg)
	if err != nil {
		t.Fatal(err)
	}
	if nik, err := postgres.OpenStaffNIK(v, mi, id, cipherNIK); err != nil || nik != "3201010101010002" {
		t.Fatalf("NIK under the registering unit: %q %v", nik, err)
	}
	if _, err := postgres.OpenStaffNIK(v, mts, id, cipherNIK); err == nil {
		t.Fatal("NIK opens under the editing unit's purpose")
	}
	if p, err := postgres.OpenStaffPhone(v, mi, id, cipherPhone); err != nil || p != "+6281234567899" {
		t.Fatalf("phone under the registering unit: %q %v", p, err)
	}
	a.as(mi, "operator")
	a.want(a.do("GET", "/staff/"+id.String(), "", "", ""), 200, "+6281234567899")
}

// A match token is spent by the assignment it creates.
func TestStaffMatchTokenIsSingleUse(t *testing.T) {
	t.Parallel()
	mi, mts := value.NewID(), value.NewID()
	a := newStaffAPI(t, mi)
	a.createStaff(staffBody(1))
	a.as(mts, "operator")
	m := a.post("/staff/match", fmt.Sprintf(`{"nuptk":%q}`, nuptk(1)))
	a.want(m, 200, "matchToken")
	var tok struct {
		MatchToken string `json:"matchToken"`
	}
	if err := json.Unmarshal(m.Body.Bytes(), &tok); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"matchToken":%q,"position":"operator","startsOn":"2026-07-01"}`, tok.MatchToken)
	a.want(a.post("/staff-assignments", body), 201, "")
	a.want(a.post("/staff-assignments", strings.Replace(body, "operator", "librarian", 1)), 422, "match-token-invalid")
}

// Without a subject the sensitive staff operations fail closed.
func TestStaffNeedsSubject(t *testing.T) {
	t.Parallel()
	mi := value.NewID()
	a := newStaffAPI(t, mi)
	a.as(mi, "")
	for _, path := range []string{"/staff/match", "/staff"} {
		body := `{"nuptk":"9999999999999999"}`
		if path == "/staff" {
			body = staffBody(1)
		}
		if w := a.post(path, body); w.Code < 400 || w.Code >= 500 && w.Code != 501 && w.Code != 503 {
			t.Fatalf("%s without a subject: %d %s", path, w.Code, w.Body.String())
		}
	}
	var n int
	if err := a.d.Owner.QueryRow(t.Context(), "SELECT count(*) FROM people.staff").Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d staff created without a subject (%v)", n, err)
	}
}

// Two requests with one idempotency key at once both return the same staff member.
func TestStaffConcurrentSameKey(t *testing.T) {
	t.Parallel()
	mi := value.NewID()
	a := newStaffAPI(t, mi)
	var wg sync.WaitGroup
	out := make(chan *httptest.ResponseRecorder, 6)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out <- a.do("POST", "/staff", "same-key", "", staffBody(1))
		}()
	}
	wg.Wait()
	close(out)
	ids := map[string]bool{}
	for w := range out {
		if w.Code != 201 {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		var s struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil {
			t.Fatal(err)
		}
		ids[s.ID] = true
	}
	if len(ids) != 1 {
		t.Fatalf("%d different staff for one key", len(ids))
	}
}

func TestOfficialStaffScope(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	a := newStaffAPI(t, unit)
	id, _ := a.createStaff(staffBody(1))
	conn, err := pgx.Connect(t.Context(), a.d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(t.Context())
	for _, scope := range []value.ID{unit, value.NewID()} {
		a.as(scope, "operator")
		ctx := a.ctx()
		err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			ok, err := a.verifier.VerifyOfficial(ctx, tx, &id, "", "", nil)
			if err != nil || ok != (unit == scope) {
				return fmt.Errorf("unexpected assignment %t (%w)", ok, err)
			}
			evidence := value.NewID()
			ok, err = a.verifier.VerifyOfficial(ctx, tx, &id, "nuptk", nuptk(1), &evidence)
			if err != nil || ok {
				return fmt.Errorf("unconfirmed identifier %t (%w)", ok, err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// Someone who left keeps their name in the unit's records; another unit of the foundation never learns it.
func TestStaffNamesStayInTheUnit(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	a := newStaffAPI(t, unit)
	id, assignment := a.createStaff(staffBody(1))
	a.want(a.do("POST", "/staff-assignments/"+assignment.String()+"/end", "", `"1"`, `{"endsOn":"2026-08-01"}`), 200, "")
	ids := []value.ID{id, value.NewID()}
	if names, err := a.people.StaffNames(a.ctx(), ids); err != nil || len(names) != 1 || names[id] != "Guru 1" {
		t.Fatal("names in the unit", names, err)
	}
	a.as(value.NewID(), "operator")
	if names, err := a.people.StaffNames(a.ctx(), ids); err != nil || len(names) != 0 {
		t.Fatal("names outside the unit", len(names), err)
	}
}
