//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// staffTrail is an audit.Service that checks the staff row is visible inside the write's transaction.
type staffTrail struct {
	mu       sync.Mutex
	fail     bool
	readFail bool
	entries  []audit.Entry
	reads    []audit.Read
}

func (a *staffTrail) RecordRead(_ context.Context, r audit.Read) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.readFail {
		return errors.New("unavailable")
	}
	a.reads = append(a.reads, r)
	return nil
}

func (a *staffTrail) Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error {
	var visible bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM staff WHERE id=$1)", e.TargetID).Scan(&visible); err != nil || !visible {
		return errors.New("missing uncommitted row")
	}
	if a.fail {
		return errors.New("unavailable")
	}
	a.entries = append(a.entries, e)
	return nil
}

func TestStaffHTTP(t *testing.T) {
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 2, PeopleDigestKey: randomKey(), PeopleEncryptionKeyV1: randomKey()}
	log := slog.New(slog.DiscardHandler)
	if err := fx.New(app.Kernel(t.Context(), cfg, log), people.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	cfg.DatabaseURL = d.AppURL
	mi, mts, foundation := value.NewID(), value.NewID(), value.NewID()
	current := mi
	ctx := func() context.Context {
		return tenancy.With(tenancy.WithSubject(t.Context(), "operator"), tenancy.Scope{Unit: current, Foundation: foundation, Subject: "operator", Write: true})
	}
	trail := &staffTrail{}
	var routes app.RoutesIn
	instance := fx.New(app.Kernel(t.Context(), cfg, log), people.Module, fx.Populate(&routes),
		fx.Provide(func() access.Service { return operator{id: value.NewID()} }, func() entitlement.Service { return quota{} },
			func() audit.Service { return trail }))
	if err := instance.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	mux := server.NewRouter(server.Options{Timeout: time.Minute, Log: log, TrustedProxy: true})
	api := huma.NewGroup(humago.New(mux.API(), huma.DefaultConfig("staff test", "1")), "/api")
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) { next(huma.WithContext(c, ctx())) })
	for _, r := range routes.All {
		if r.Module == people.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	call := func(method, path, match, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx(), method, "/api"+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if match != "" {
			req.Header.Set("If-Match", match)
		} else if method == "POST" && !strings.HasSuffix(path, "/match") && !strings.HasSuffix(path, "/end") {
			req.Header.Set("Idempotency-Key", value.NewID().String())
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	status := func(w *httptest.ResponseRecorder, want int) {
		t.Helper()
		if w.Code != want {
			t.Fatalf("status %d, want %d", w.Code, want)
		}
	}
	problem := func(w *httptest.ResponseRecorder, want int, slug string) {
		t.Helper()
		status(w, want)
		if !strings.Contains(w.Body.String(), slug) {
			t.Fatalf("missing problem %s", slug)
		}
	}
	decode := func(w *httptest.ResponseRecorder, out any) {
		t.Helper()
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	events := func() int {
		var n int
		if err := d.Owner.QueryRow(t.Context(), "SELECT count(*) FROM people.outbox WHERE name='people.staff_assignment_ended'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const rina = `{"fullName":"Rina Susanti","gender":"female","nuptk":"1234567890123456","nik":"3201010101010001","assignment":{"position":"teacher","startsOn":"2026-07-01"}}`

	// AC-053: staff with a first assignment; the audit write sees the row in its own transaction.
	trail.fail = true
	problem(call("POST", "/staff", "", rina), 503, "audit-unavailable")
	var n int
	if err := d.Owner.QueryRow(t.Context(), "SELECT count(*) FROM people.staff").Scan(&n); err != nil || n != 0 {
		t.Fatalf("failed audit committed %d staff (%v)", n, err)
	}
	trail.fail = false
	created := call("POST", "/staff", "", rina)
	status(created, 201)
	var staff struct {
		ID          value.ID `json:"id"`
		NIKMasked   string   `json:"nikMasked"`
		Assignments []struct {
			ID      value.ID `json:"id"`
			Version int32    `json:"version"`
		} `json:"assignments"`
	}
	decode(created, &staff)
	if staff.NIKMasked != "************0001" || len(staff.Assignments) != 1 || len(trail.entries) != 1 {
		t.Fatal("unexpected staff creation or audit result")
	}
	if strings.Contains(created.Body.String(), "3201010101010001") {
		t.Fatal("NIK echoed")
	}
	list := call("GET", "/staff", "", "")
	status(list, 200)
	if !strings.Contains(list.Body.String(), `"teacher"`) {
		t.Fatal("list lacks the position")
	}

	// AC-054: malformed identifiers are refused and a taken one is `staff-exists`, also from another unit.
	problem(call("POST", "/staff", "", strings.Replace(rina, "1234567890123456", "123456789012345", 1)), 422, "body.nuptk")
	for _, field := range []string{`"nip":"12345678901234567"`, `"nuptk":"123456789012345"`, `"nik":"123456789012345"`, `"email":"rina@"`, `"phone":"12345"`} {
		bad := strings.Replace(rina, `"nuptk":"1234567890123456","nik":"3201010101010001"`, field, 1)
		problem(call("POST", "/staff", "", bad), 422, "validation-failed")
	}
	current = mts
	problem(call("POST", "/staff", "", strings.Replace(rina, `,"nik":"3201010101010001"`, "", 1)), 409, "staff-exists")
	problem(call("POST", "/staff", "", rina), 409, "staff-exists")

	// AC-055: the MTs matches the NUPTK and adds an assignment with the token; each unit sees only its own.
	status(call("GET", "/staff/"+staff.ID.String(), "", ""), 404)
	match := call("POST", "/staff/match", "", `{"nuptk":"1234567890123456"}`)
	status(match, 200)
	var token struct {
		MatchToken string `json:"matchToken"`
		MaskedName string `json:"maskedName"`
	}
	decode(match, &token)
	if token.MaskedName != "R*** S******" || strings.Contains(match.Body.String(), "Rina") {
		t.Fatal("match leaked the name")
	}
	problem(call("POST", "/staff/match", "", `{"nuptk":"9999999999999999"}`), 404, "no-staff-match")
	problem(call("POST", "/staff-assignments", "", `{"matchToken":"`+strings.Repeat("a", 32)+`","position":"teacher","startsOn":"2026-07-01"}`), 422, "match-token-invalid")
	status(call("POST", "/staff-assignments", "", `{"matchToken":"`+token.MatchToken+`","position":"teacher","startsOn":"2026-07-01"}`), 201)
	inMTS := call("GET", "/staff/"+staff.ID.String(), "", "")
	status(inMTS, 200)
	var detail struct {
		Assignments []struct{ ID value.ID } `json:"assignments"`
	}
	decode(inMTS, &detail)
	if len(detail.Assignments) != 1 || detail.Assignments[0].ID == staff.Assignments[0].ID {
		t.Fatalf("the MTs sees %d assignments, want only its own", len(detail.Assignments))
	}
	if len(trail.reads) != 2 || trail.reads[0].Operation != "matchStaff" || trail.reads[1].Operation != "getStaff" {
		t.Fatalf("sensitive read not logged: %+v", trail.reads)
	}

	for _, u := range []value.ID{mi, mts} {
		current = u
		page := call("GET", "/staff", "", "")
		status(page, 200)
		if !strings.Contains(page.Body.String(), staff.ID.String()) || !strings.Contains(page.Body.String(), `"teacher"`) {
			t.Fatal("staff missing from unit list")
		}
	}
	status(call("PATCH", "/staff-assignments/"+detail.Assignments[0].ID.String(), `"1"`, `{"position":"treasurer"}`), 200)
	current = mi
	own := call("GET", "/staff/"+staff.ID.String(), "", "")
	status(own, 200)
	if !strings.Contains(own.Body.String(), staff.Assignments[0].ID.String()) || strings.Contains(own.Body.String(), "treasurer") {
		t.Fatal("unexpected assignment scope")
	}
	// AC-056: a duplicate position is refused; ending publishes the event once with the positions left.
	current = mi
	problem(call("POST", "/staff-assignments", "", `{"staffId":"`+staff.ID.String()+`","position":"teacher","startsOn":"2026-08-01"}`), 409, "assignment-exists")
	end := `{"endsOn":"2027-03-31"}`
	assignment := "/staff-assignments/" + staff.Assignments[0].ID.String()
	status(call("POST", assignment+"/end", "\"1\"", end), 200)
	if events() != 1 {
		t.Fatalf("%d staff_assignment_ended events, want 1", events())
	}
	var payload people.StaffAssignmentEndedV1
	var raw []byte
	if err := d.Owner.QueryRow(t.Context(), "SELECT payload FROM people.outbox WHERE name='people.staff_assignment_ended'").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &payload); err != nil || payload.ActiveAssignmentsLeft != 0 || payload.UnitID != mi || payload.StaffID != staff.ID {
		t.Fatalf("event payload %+v (%v)", payload, err)
	}
	problem(call("POST", assignment+"/end", "\"2\"", end), 409, "assignment-ended")
	problem(call("PATCH", assignment, "\"2\"", `{"position":"treasurer"}`), 409, "assignment-ended")
	if events() != 1 {
		t.Fatal("a refused end published another event")
	}
	problem(call("POST", "/staff-assignments/"+value.NewID().String()+"/end", "\"1\"", end), 404, "not-found")

	// AC-057: search stays in the unit.
	status(call("POST", "/staff", "", `{"fullName":"Dedi Kurnia","gender":"male","assignment":{"position":"operator","startsOn":"2026-07-01"}}`), 201)
	if w := call("GET", "/staff?q=dedi", "", ""); !strings.Contains(w.Body.String(), "Dedi Kurnia") {
		t.Fatal("the MI cannot find its own staff")
	}
	current = mts
	if w := call("GET", "/staff?q=dedi", "", ""); strings.Contains(w.Body.String(), "Dedi") {
		t.Fatal("the MTs found MI staff")
	}

	// Updates need the current version and keep the NIK out of the audit values.
	current = mi
	status(call("PATCH", "/staff/"+staff.ID.String(), "\"1\"", `{"phone":"+6281234567890"}`), 200)
	problem(call("PATCH", "/staff/"+staff.ID.String(), "\"1\"", `{"phone":"+6281234567891"}`), 412, "version-conflict")
	status(call("PATCH", "/staff/"+staff.ID.String(), "\"2\"", `{"nik":"3201010101010002"}`), 200)
	for _, e := range trail.entries {
		for _, c := range e.Changes {
			if strings.Contains(string(c.Old)+string(c.New), "3201010101") {
				t.Fatal("audit change carries a NIK")
			}
		}
	}
}
