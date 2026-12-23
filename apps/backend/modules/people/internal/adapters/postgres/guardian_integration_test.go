//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/adapters/postgres"
)

func (a *staffAPI) createChild(nis string) value.ID {
	a.t.Helper()
	w := a.post("/students", fmt.Sprintf(`{"fullName":"Synthetic %s","birthDate":"2016-05-12","gender":"male","nis":"%s","admission":{"kind":"new"}}`, nis, nis))
	a.want(w, 201, "")
	var out struct{ ID value.ID }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		a.t.Fatal(err)
	}
	return out.ID
}

func TestGuardianScopeAndPIN(t *testing.T) {
	t.Parallel()
	u, v := value.NewID(), value.NewID()
	a := newPeopleAPI(t, u, true)
	child := a.createChild("A1")
	w := a.post("/guardians", fmt.Sprintf(`{"fullName":"Synthetic Parent","phone":"+628123456789","link":{"studentId":"%s","relationship":"mother","isPrimary":true}}`, child))
	a.want(w, 201, "")
	var g struct {
		ID    value.ID
		Links []struct{ ID value.ID }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &g); err != nil || len(g.Links) != 1 {
		t.Fatalf("guardian link: %v", err)
	}
	link := "/guardian-links/" + g.Links[0].ID.String()
	path := "/guardians/" + g.ID.String()
	ev := value.NewID()
	a.as(v, "operator")
	a.want(a.do("GET", path, "", "", ""), 404, "not-found")
	if err := a.evidence.RegisterGuardianEvidence(a.ctx(), ev); err != nil {
		t.Fatal(err)
	}
	a.as(u, "operator")
	attest := func(id value.ID) string {
		r := a.do("PATCH", link, value.NewID().String(), `"1"`, fmt.Sprintf(`{"authority":{"basis":"parental_authority","evidenceRef":"%s","validFrom":"2025-01-01"}}`, id))
		if r.Code != 422 && r.Code != 200 {
			t.Fatalf("authority: %d %s", r.Code, r.Body)
		}
		return r.Body.String()
	}
	if bad, missing := attest(ev), attest(value.NewID()); bad != missing || !strings.Contains(bad, "validation-failed") {
		t.Fatalf("foreign reference differs: %s %s", bad, missing)
	}
	local := value.NewID()
	if err := a.evidence.RegisterGuardianEvidence(a.ctx(), local); err != nil {
		t.Fatal(err)
	}
	if body := attest(local); !strings.Contains(body, "verified") {
		t.Fatal(body)
	}
	a.want(a.post(path+"/pin", `{"pin":"319827","pinConfirmation":"319827"}`), 200, "active")
	caller, err := a.d.Owner.Begin(a.ctx())
	if err != nil {
		t.Fatal(err)
	}
	attempts := make(chan error, 2)
	for range 2 {
		go func() { attempts <- a.people.VerifyGuardianPIN(a.ctx(), g.ID, "319828") }()
	}
	seen := map[int32]bool{}
	for range 2 {
		err := <-attempts
		var wrong *people.ErrPINIncorrect
		if !errors.As(err, &wrong) {
			t.Fatal(err)
		}
		seen[wrong.AttemptsLeft] = true
	}
	if err := caller.Rollback(a.ctx()); err != nil {
		t.Fatal(err)
	}
	if !seen[4] || !seen[3] {
		t.Fatal(seen)
	}
	for i := 3; i <= 4; i++ {
		var wrong *people.ErrPINIncorrect
		if err := a.people.VerifyGuardianPIN(a.ctx(), g.ID, "319828"); !errors.As(err, &wrong) || wrong.AttemptsLeft != int32(5-i) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	for _, p := range []string{"319828", "319827"} {
		var locked *people.ErrPINLocked
		if err := a.people.VerifyGuardianPIN(a.ctx(), g.ID, p); !errors.As(err, &locked) {
			t.Fatalf("lock: %v", err)
		}
	}
	a.want(a.post(path+"/pin/reset", `{"pin":"319826","pinConfirmation":"319826","identityCheck":"known_in_person"}`), 200, "active")
	if err := a.people.VerifyGuardianPIN(a.ctx(), g.ID, "319826"); err != nil {
		t.Fatal(err)
	}
	checkConcurrentPIN(t, a, g.ID)
}

func checkConcurrentPIN(t *testing.T, a *staffAPI, id value.ID) {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), a.d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	store := postgres.NewStudentStore(pool, nil, nil, nil)
	store.Vault, err = postgres.NewVault(a.cfg)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	check := func(hash, pin string, pepper [32]byte) bool {
		calls.Add(1)
		return postgres.CheckPIN(hash, pin, pepper)
	}
	const attempts = 3
	results := make(chan error, attempts)
	for range attempts {
		go func() {
			result, err := postgres.VerifyWithCheck(store, a.ctx(), id, "319826", "unspecified", time.Now(), check)
			if err == nil && !result.Correct {
				err = errors.New("correct PIN refused")
			}
			results <- err
		}()
	}
	for range attempts {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != attempts {
		t.Fatalf("%d hash checks for %d attempts", calls.Load(), attempts)
	}
}

type guardianTrail struct{ *staffTrail }

func (a guardianTrail) Record(_ context.Context, _ pgx.Tx, e audit.Entry) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = append(a.entries, e)
	return nil
}

type transferUnits struct {
	org.Service
	api *staffAPI
}

func (u transferUnits) Unit(_ context.Context, id value.ID) (org.UnitInfo, error) {
	return org.UnitInfo{ID: id, FoundationID: u.api.Foundry, Name: "Synthetic School"}, nil
}

func TestTransferDecision(t *testing.T) {
	t.Parallel()
	src, dst := value.NewID(), value.NewID()
	a := newPeopleAPI(t, src, true)
	a.Peers = []org.TransferUnit{{ID: dst, Name: "Destination School"}}
	a.want(a.do("GET", "/transfer-units", "", "", ""), 200, `"name":"Destination School"`)
	child := a.createChild("A2")
	a.want(a.post("/guardians", fmt.Sprintf(`{"fullName":"Synthetic Parent","phone":"+628123456789","link":{"studentId":"%s","relationship":"mother","isPrimary":true}}`, child)), 201, "")
	a.want(a.post("/guardians", fmt.Sprintf(`{"fullName":"Synthetic Other","phone":"+628123456780","link":{"studentId":"%s","relationship":"father","isPrimary":false}}`, child)), 201, "")

	path := "/students/" + child.String()
	a.want(a.do("POST", path+"/transfer-out", "", `"1"`, fmt.Sprintf(`{"destination":{"kind":"within_foundation","unitId":"%s"},"effectiveOn":"%s"}`, dst, value.DayOf(time.Now()))), 200, "transferred_out")
	a.want(a.do("GET", path+"/status-history", "", "", ""), 200, fmt.Sprintf(`"destinationUnitId":"%s","destinationSchoolName":"Destination School"`, dst))
	events := func(direction string, unit value.ID) int {
		var n int
		if err := a.d.Owner.QueryRow(a.ctx(), "SELECT count(*) FROM people.outbox WHERE name='people.student_transferred' AND payload->>'direction'=$1 AND payload->>'unitId'=$2::uuid::text", direction, unit).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := events("out", src); n != 1 {
		t.Fatalf("AC-029: %d departures published", n)
	}
	a.as(dst, "operator")
	r := a.do("GET", "/incoming-transfers", "", "", "")
	a.want(r, 200, "pending")
	var offers struct{ Items []struct{ ID value.ID } }
	if err := json.Unmarshal(r.Body.Bytes(), &offers); err != nil || len(offers.Items) != 1 {
		t.Fatal(r.Body)
	}
	offer := "/incoming-transfers/" + offers.Items[0].ID.String()
	a.want(a.do("GET", offer, "", "", ""), 200, "pending")
	reads := a.Trail.reads
	if len(reads) < 2 {
		t.Fatal("missing transfer audits")
	}
	for i, op := range []string{"listIncomingTransfers", "getIncomingTransfer"} {
		read := reads[len(reads)-2+i]
		if read.Operation != op || read.TargetType != "people.transfer" || len(read.TargetIDs) != 1 || read.TargetIDs[0] != offers.Items[0].ID {
			t.Fatalf("missing audit for %s", op)
		}
	}
	a.Trail.readFail = true
	for _, url := range []string{"/incoming-transfers", offer} {
		response := a.do("GET", url, "", "", "")
		a.want(response, 503, "audit-unavailable")
		if strings.Contains(response.Body.String(), "studentName") {
			t.Fatal("unaudited disclosure")
		}
	}
	a.Trail.readFail = false
	key, body := value.NewID().String(), fmt.Sprintf(`{"effectiveOn":"%s","nis":"B1"}`, value.DayOf(time.Now()))
	for range 2 {
		accepted := a.do("POST", offer+"/accept", key, "", body)
		a.want(accepted, 201, "active")
		var incoming struct{ ID value.ID }
		if err := json.Unmarshal(accepted.Body.Bytes(), &incoming); err != nil {
			t.Fatal(err)
		}
		arrived := "/students/" + incoming.ID.String()
		var family struct {
			Items []struct {
				Relationship string
				IsPrimary    bool
			}
		}
		if err := json.Unmarshal(a.do("GET", arrived+"/guardians", "", "", "").Body.Bytes(), &family); err != nil {
			t.Fatal(err)
		}
		if g := family.Items; len(g) != 2 || g[0].Relationship != "mother" || !g[0].IsPrimary || g[1].Relationship != "father" || g[1].IsPrimary {
			t.Fatalf("AC-031: guardians %+v", g)
		}
		a.want(a.do("GET", arrived+"/status-history", "", "", ""), 200, "transferred_in")
	}
	var kept int
	if err := a.d.Owner.QueryRow(a.ctx(), "SELECT count(*) FROM people.transfer_offer WHERE snapshot IS NOT NULL").Scan(&kept); err != nil || kept != 0 || events("in", dst) != 1 {
		t.Fatalf("AC-031: %d snapshots kept: %v", kept, err)
	}
	a.want(a.do("GET", offer, "", "", ""), 200, "accepted")
	a.want(a.do("POST", offer+"/decline", "", `"1"`, `{"reason":"Synthetic reason"}`), 409, "transfer-not-pending")
	a.as(src, "operator")
	a.want(a.do("PATCH", path, "", `"2"`, `{"address":"Synthetic address"}`), 409, "student-read-only")
	a.as(src, "principal")
	a.want(a.do("POST", path+"/reinstate", "", `"2"`, `{"reason":"Synthetic reason"}`), 409, "transfer-already-accepted")
}
func (u transferUnits) TransferUnits(context.Context) ([]org.TransferUnit, error) {
	return u.api.Peers, nil
}

type familyQuota struct{ quota }

func (familyQuota) CheckStudentQuota(context.Context, int32, int32, value.Date) error { return nil }

func TestGuardianMatchAndPrimary(t *testing.T) {
	t.Parallel()
	u, v := value.NewID(), value.NewID()
	a := newPeopleAPI(t, u, true)
	first := a.createChild("G1")
	w := a.post("/guardians", fmt.Sprintf(`{"fullName":"Synthetic Adult","phone":"+628123456789","link":{"studentId":"%s","relationship":"mother","isPrimary":true}}`, first))
	a.want(w, 201, "")
	var g struct{ ID value.ID }
	if err := json.Unmarshal(w.Body.Bytes(), &g); err != nil {
		t.Fatal(err)
	}
	a.as(v, "operator")
	second := a.createChild("G2")
	match := a.post("/guardians/match", `{"phone":"+628123456789"}`)
	a.want(match, 200, "matchToken")
	if strings.Contains(match.Body.String(), g.ID.String()) {
		t.Fatal("foreign guardian ID disclosed")
	}
	var result struct{ Items []struct{ MatchToken string } }
	if err := json.Unmarshal(match.Body.Bytes(), &result); err != nil || len(result.Items) != 1 {
		t.Fatal(match.Body)
	}
	path := "/students/" + second.String() + "/guardians"
	link := fmt.Sprintf(`{"matchToken":"%s","relationship":"mother","isPrimary":true}`, result.Items[0].MatchToken)
	a.as(v, "other")
	a.want(a.post(path, link), 422, "match-token-invalid")
	a.as(v, "operator")
	a.want(a.post(path, link), 201, "mother")
	detail := a.do("GET", "/guardians/"+g.ID.String(), "", "", "")
	a.want(detail, 200, second.String())
	if strings.Contains(detail.Body.String(), first.String()) {
		t.Fatal("foreign child disclosed")
	}
	a.Trail.readFail = true
	a.want(a.do("GET", "/guardians/"+g.ID.String(), "", "", ""), 503, "audit-unavailable")
	a.Trail.readFail = false
	results := make(chan int, 2)
	for i := range 2 {
		go func() {
			r := a.post("/guardians", fmt.Sprintf(`{"fullName":"Synthetic Adult %d","phone":"+62812345670%d","link":{"studentId":"%s","relationship":"father","isPrimary":true}}`, i, i, second))
			results <- r.Code
		}()
	}
	for range 2 {
		if code := <-results; code != 201 {
			t.Errorf("guardian creation %d", code)
		}
	}
	var count int
	if err := a.d.Owner.QueryRow(a.ctx(), "SELECT count(*) FROM people.guardian_link WHERE student_id=$1 AND is_primary AND ended_at IS NULL", second).Scan(&count); err != nil || count != 1 {
		t.Fatalf("primary count %d: %v", count, err)
	}
}

func TestTransferLifecycle(t *testing.T) {
	t.Parallel()
	src, dst := value.NewID(), value.NewID()
	a := newPeopleAPI(t, src, true)
	a.Peers = []org.TransferUnit{{ID: dst, Name: "Destination School"}}
	today := value.DayOf(time.Now())
	for i, mode := range []string{"expire", "reverse", "race", "decline"} {
		a.as(src, "operator")
		child := a.createChild(fmt.Sprintf("T%d", i))
		path := "/students/" + child.String()
		transfer := func(id value.ID) string {
			return fmt.Sprintf(`{"destination":{"kind":"within_foundation","unitId":"%s"},"effectiveOn":"%s"}`, id, today)
		}
		for _, id := range []value.ID{src, value.NewID()} {
			a.want(a.do("POST", path+"/transfer-out", "", `"1"`, transfer(id)), 422, "destination-unit-invalid")
		}
		a.want(a.do("POST", path+"/transfer-out", "", `"1"`, transfer(dst)), 200, "transferred_out")
		var id value.ID
		if err := a.d.Owner.QueryRow(a.ctx(), "SELECT id FROM people.transfer_offer WHERE source_student_id=$1", child).Scan(&id); err != nil {
			t.Fatal(err)
		}
		offer := "/incoming-transfers/" + id.String()
		a.as(value.NewID(), "operator")
		a.want(a.do("GET", offer, "", "", ""), 404, "not-found")
		a.as(dst, "operator")
		accept := func() int {
			return a.post(offer+"/accept", fmt.Sprintf(`{"effectiveOn":"%s","nis":"Z%d"}`, today, i)).Code
		}
		decline := func() int { return a.do("POST", offer+"/decline", "", `"1"`, `{"reason":"Synthetic reason"}`).Code }
		switch mode {
		case "expire":
			if _, err := a.d.Owner.Exec(a.ctx(), "UPDATE people.transfer_offer SET expires_at=now()-interval '1 day' WHERE id=$1", id); err != nil {
				t.Fatal(err)
			}
			if code := accept(); code != 409 {
				t.Fatalf("expired acceptance %d", code)
			}
			if err := people.PurgeIdentifiers(a.ctx(), a.d.ReconcileURL); err != nil {
				t.Fatal(err)
			}
			a.want(a.do("GET", offer, "", "", ""), 200, "expired")
		case "reverse":
			a.as(src, "principal")
			a.want(a.do("POST", path+"/reinstate", "", `"2"`, `{"reason":"Synthetic reason"}`), 200, "active")
			a.want(a.do("GET", path+"/status-history", "", "", ""), 200, "reversesEntryId")
			a.as(dst, "operator")
			a.want(a.do("GET", offer, "", "", ""), 200, "cancelled")
		case "race":
			codes := make(chan int, 2)
			go func() { codes <- accept() }()
			go func() { codes <- decline() }()
			first, second := <-codes, <-codes
			if first == 409 {
				first, second = second, first
			}
			if (first != 200 && first != 201) || second != 409 {
				t.Fatalf("decisions %d %d", first, second)
			}
		case "decline":
			if code := decline(); code != 200 {
				t.Fatalf("decline %d", code)
			}
		}
		var purged bool
		if err := a.d.Owner.QueryRow(a.ctx(), "SELECT snapshot IS NULL FROM people.transfer_offer WHERE id=$1", id).Scan(&purged); err != nil || !purged {
			t.Fatalf("%s retained snapshot: %v", mode, err)
		}
	}
}
