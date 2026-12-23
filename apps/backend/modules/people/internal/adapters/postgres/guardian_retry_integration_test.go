//go:build integration

package postgres_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestGuardianConcurrentCreateRetry(t *testing.T) {
	t.Parallel()
	a := newPeopleAPI(t, value.NewID(), true)
	child := a.createChild("ABC1")
	ctx := t.Context()
	tx, e := a.d.Owner.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, e = tx.Exec(ctx, "SELECT id FROM people.student WHERE id=$1 FOR UPDATE", child)
	if e != nil {
		t.Fatal(e)
	}
	key := value.NewID().String()
	body := fmt.Sprintf(`{"fullName":"Synthetic Parent","nik":%q,"link":{"studentId":%q,"relationship":"mother","isPrimary":true}}`, parentNIK, child)
	results := make(chan int, 2)
	for range 2 {
		go func() { results <- a.do("POST", "/guardians", key, "", body).Code }()
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		var n int
		e = a.d.Owner.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock' AND pid<>pg_backend_pid()").Scan(&n)
		if e != nil {
			t.Fatal(e)
		}
		if n >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("concurrent writes not established")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if e = tx.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	x, y := <-results, <-results
	if x != 201 || y != 201 {
		t.Errorf("same create key and body got %d and %d, expected two 201", x, y)
	}
}

func TestGuardianResetRetry(t *testing.T) {
	t.Parallel()
	a := newPeopleAPI(t, value.NewID(), true)
	g := a.guardian(a.createChild("XYZ1"), "Synthetic Parent", "mother", "")
	path := "/guardians/" + g.ID.String() + "/pin"
	setKey := value.NewID().String()
	set := `{"pin":"530219","pinConfirmation":"530219"}`
	one := a.do("POST", path, setKey, "", set)
	two := a.do("POST", path, setKey, "", set)
	if one.Code != 200 || two.Code != 200 || one.Body.String() != two.Body.String() || two.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("PIN setup retry: %d/%d", one.Code, two.Code)
	}
	key := value.NewID().String()
	for range 2 {
		a.want(a.do("POST", path+"/reset", key, "", `{"pin":"530299","pinConfirmation":"530299","identityCheck":"ktp"}`), 200, "active")
	}
	if w := a.do("POST", path+"/reset", key, "", `{"pin":"530291","pinConfirmation":"530291","identityCheck":"ktp"}`); w.Code != 422 {
		t.Errorf("changed reset: %d", w.Code)
	}
	// A retry after a later lock must leave the lock in force.
	if _, err := a.d.Owner.Exec(t.Context(), "UPDATE people.guardian_pin SET failed_attempts=0,locked_until=now()+interval '30 minutes' WHERE guardian_id=$1", g.ID); err != nil {
		t.Fatal(err)
	}
	a.want(a.do("POST", path+"/reset", key, "", `{"pin":"530299","pinConfirmation":"530299","identityCheck":"ktp"}`), 200, "active")
	var locked bool
	if err := a.d.Owner.QueryRow(t.Context(), "SELECT locked_until>now() FROM people.guardian_pin WHERE guardian_id=$1", g.ID).Scan(&locked); err != nil || !locked {
		t.Fatalf("lock lost on retry: %v", err)
	}
	var n int
	if e := a.d.Owner.QueryRow(t.Context(), "SELECT count(*) FROM people.outbox WHERE name='people.guardian_pin_reset'").Scan(&n); e != nil {
		t.Fatal(e)
	}
	if n != 1 {
		t.Errorf("same key got %d reset events, expected 1", n)
	}
}

func TestGuardianSharedContact(t *testing.T) {
	t.Parallel()
	u, v := value.NewID(), value.NewID()
	a := newPeopleAPI(t, u, true)
	first := a.createChild("AAA1")
	body := fmt.Sprintf(`{"fullName":"Synthetic Parent","nik":%q,"link":{"studentId":%q,"relationship":"mother","isPrimary":true}}`, parentNIK, first)
	key := value.NewID().String()
	var g familyGuardian
	a.read(a.do("POST", "/guardians", key, "", body), 201, &g)
	path := "/guardians/" + g.ID.String()
	a.as(v, "operator")
	patch := func() int { return a.do("PATCH", path, "", `"1"`, fmt.Sprintf(`{"phone":%q}`, parentPhone)).Code }
	if n := patch(); n != 404 {
		t.Fatalf("unlinked update %d", n)
	}
	child := a.createChild("BBB1")
	a.want(a.post("/students/"+child.String()+"/guardians", fmt.Sprintf(`{"matchToken":%q,"relationship":"mother","isPrimary":true}`, a.matchToken(fmt.Sprintf(`{"nik":%q}`, parentNIK)))), 201, "")
	if n := patch(); n != 200 {
		t.Fatalf("linked update %d", n)
	}
	a.as(u, "operator")
	if n := patch(); n != 412 {
		t.Fatalf("stale version %d", n)
	}
	var detail struct {
		Phone string
		Links []familyLink
	}
	a.read(a.do("GET", path, "", "", ""), 200, &detail)
	if detail.Phone != parentPhone || len(detail.Links) != 1 || detail.Links[0].StudentID != first {
		t.Fatal("shared detail wrong")
	}
	t.Log("unlinked update 404, linked update shared, stale update 412, one local child")
	var retry struct {
		Phone   string
		Version int
	}
	a.read(a.do("POST", "/guardians", key, "", body), 201, &retry)
	if retry.Phone != "" || retry.Version != 1 {
		t.Error("retry did not return original guardian")
	}
	a.as(u, "other")
	a.want(a.do("POST", "/guardians", key, "", body), 422, "idempotency-key-reused")
	a.as(u, "operator")
	a.Trail.readFail = true
	var again struct{ Phone string }
	w := a.do("POST", "/guardians", key, "", body)
	if w.Code != 503 {
		t.Errorf("audit unavailable: status %d", w.Code)
	}
	if w.Code == 201 {
		a.read(w, 201, &again)
	}
	if again.Phone != "" {
		t.Error("retry returned newer contact while read audit unavailable")
	}
}

func TestGuardianMatchLimit(t *testing.T) {
	t.Parallel()
	a := newPeopleAPI(t, value.NewID(), true)
	payload := fmt.Sprintf(`{"nik":%q}`, parentNIK)
	for i := range 20 {
		if i == 10 {
			a.as(value.NewID(), "operator")
		}
		a.want(a.post("/guardians/match", payload), 404, "")
	}
	w := a.post("/guardians/match", payload)
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Errorf("21st match status %d, Retry-After present %v", w.Code, w.Header().Get("Retry-After") != "")
	}
	a.as(value.NewID(), "other")
	a.want(a.post("/guardians/match", payload), 404, "")
	if _, err := a.d.Owner.Exec(t.Context(), "UPDATE people.guardian_match_attempt SET created_at=created_at-interval '1 hour'"); err != nil {
		t.Fatal(err)
	}
	a.as(value.NewID(), "operator")
	a.want(a.post("/guardians/match", payload), 404, "")
}

func TestGuardianUpdateReadAudit(t *testing.T) {
	t.Parallel()
	a := newPeopleAPI(t, value.NewID(), true)
	g := a.guardian(a.createChild("XX1"), "Synthetic Parent", "mother", "")
	a.Trail.readFail = true
	a.want(a.do("PATCH", "/guardians/"+g.ID.String(), "", `"1"`, fmt.Sprintf(`{"phone":%q}`, parentPhone)), 503, "audit-unavailable")
}
