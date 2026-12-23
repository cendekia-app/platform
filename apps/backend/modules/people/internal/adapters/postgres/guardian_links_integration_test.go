//go:build integration

package postgres_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	parentNIK   = "3201234567890001"
	parentPhone = "+6281234567890"
)

type familyLink struct {
	ID           value.ID `json:"id"`
	GuardianID   value.ID `json:"guardianId"`
	StudentID    value.ID `json:"studentId"`
	IsPrimary    bool     `json:"isPrimary"`
	EndedAt      *string  `json:"endedAt"`
	Version      int32    `json:"version"`
	Relationship string   `json:"relationship"`
}

type familyGuardian struct {
	ID    value.ID     `json:"id"`
	Count int32        `json:"linkedStudentCount"`
	Links []familyLink `json:"links"`
}

func (a *staffAPI) read(w *httptest.ResponseRecorder, status int, out any) {
	a.t.Helper()
	a.want(w, status, "")
	if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
		a.t.Fatal(err)
	}
}

func (a *staffAPI) guardian(child value.ID, name, relationship, fields string) familyGuardian {
	a.t.Helper()
	var g familyGuardian
	a.read(a.post("/guardians", fmt.Sprintf(`{"fullName":%q,%s"link":{"studentId":%q,"relationship":%q,"isPrimary":true}}`, name, fields, child, relationship)), 201, &g)
	return g
}

func (a *staffAPI) children(child value.ID, query string) []familyLink {
	a.t.Helper()
	var page struct{ Items []familyLink }
	a.read(a.do("GET", "/students/"+child.String()+"/guardians"+query, "", "", ""), 200, &page)
	return page.Items
}

func (a *staffAPI) matchToken(body string) string {
	a.t.Helper()
	var found struct{ Items []struct{ MatchToken string } }
	a.read(a.post("/guardians/match", body), 200, &found)
	if len(found.Items) != 1 {
		a.t.Fatalf("%d matches, want 1", len(found.Items))
	}
	return found.Items[0].MatchToken
}

// AC-038 and AC-039: a guardian is recorded with a first link, and duplicates across the foundation name no one.
func TestGuardianFirstLinkAndDuplicates(t *testing.T) {
	t.Parallel()
	mi, mts := value.NewID(), value.NewID()
	a := newPeopleAPI(t, mi, true)
	ahmad := a.createChild("MI1")
	wati := a.guardian(ahmad, "Wati Contoh", "mother", fmt.Sprintf(`"nik":%q,"phone":%q,`, parentNIK, parentPhone))
	if len(wati.Links) != 1 || !wati.Links[0].IsPrimary || wati.Links[0].Relationship != "mother" || wati.Links[0].StudentID != ahmad {
		t.Fatalf("first link %+v", wati.Links)
	}
	var events int
	if err := a.d.Owner.QueryRow(t.Context(), "SELECT count(*) FROM people.outbox WHERE name='people.guardian_linked'").Scan(&events); err != nil || events != 1 {
		t.Fatalf("%d guardian_linked events (%v), want 1", events, err)
	}

	a.as(mts, "operator")
	budi := a.createChild("MTS1")
	create := func(fields string) *httptest.ResponseRecorder {
		return a.post("/guardians", fmt.Sprintf(`{"fullName":"Wati Lain",%s,"link":{"studentId":%q,"relationship":"mother","isPrimary":true}}`, fields, budi))
	}
	nameless := func(w *httptest.ResponseRecorder, status int, slug string) {
		t.Helper()
		a.want(w, status, slug)
		if body := w.Body.String(); strings.Contains(body, "Wati") || strings.Contains(body, wati.ID.String()) {
			t.Fatal("the refusal names the match")
		}
	}
	nameless(create(fmt.Sprintf(`"nik":%q`, parentNIK)), 409, "guardian-exists")
	nameless(create(fmt.Sprintf(`"nik":%q,"phone":%q,"acknowledgePossibleDuplicate":true`, parentNIK, parentPhone)), 409, "guardian-exists")
	nameless(create(fmt.Sprintf(`"phone":%q`, parentPhone)), 422, "possible-duplicate-guardian")
	if links := a.children(budi, ""); len(links) != 0 {
		t.Fatalf("a refused guardian left %d links", len(links))
	}
	a.want(create(fmt.Sprintf(`"phone":%q,"acknowledgePossibleDuplicate":true`, parentPhone)), 201, "")
}

// AC-040 and AC-041: a sibling's guardian is linked by a token, which works once for one operator, unit and 15 minutes.
func TestGuardianLinkByToken(t *testing.T) {
	t.Parallel()
	mi, mts := value.NewID(), value.NewID()
	a := newPeopleAPI(t, mi, true)
	ahmad := a.createChild("MI1")
	wati := a.guardian(ahmad, "Wati Contoh", "mother", fmt.Sprintf(`"nik":%q,`, parentNIK))
	byNIK := fmt.Sprintf(`{"nik":%q}`, parentNIK)
	fromMI := a.matchToken(byNIK)

	a.as(mts, "operator")
	budi := a.createChild("MTS1")
	path := "/students/" + budi.String() + "/guardians"
	link := func(selector, id string) *httptest.ResponseRecorder {
		return a.post(path, fmt.Sprintf(`{%q:%q,"relationship":"mother","isPrimary":true}`, selector, id))
	}
	a.want(link("matchToken", fromMI), 422, "match-token-invalid")
	a.want(link("guardianId", wati.ID.String()), 404, "not-found")

	a.as(mts, "colleague")
	colleague := a.matchToken(byNIK)
	a.as(mts, "operator")
	a.want(link("matchToken", colleague), 422, "match-token-invalid")

	expired := a.matchToken(byNIK)
	if _, err := a.d.Owner.Exec(t.Context(), "UPDATE people.guardian_match SET expires_at=expires_at-interval '16 minutes'"); err != nil {
		t.Fatal(err)
	}
	a.want(link("matchToken", expired), 422, "match-token-invalid")

	fresh := a.matchToken(byNIK)
	a.want(link("matchToken", fresh), 201, "")
	a.want(link("matchToken", fresh), 422, "match-token-invalid")
	a.want(link("matchToken", a.matchToken(byNIK)), 409, "guardian-already-linked")
	var inMTS familyGuardian
	a.read(a.do("GET", "/guardians/"+wati.ID.String(), "", "", ""), 200, &inMTS)
	if inMTS.Count != 1 || len(inMTS.Links) != 1 || inMTS.Links[0].StudentID != budi {
		t.Fatalf("the MTs sees %+v, want only its own child", inMTS)
	}
	a.want(a.post("/guardians/match", `{"nik":"3201234567890009"}`), 404, "no-guardian-match")
}

// AC-042 and AC-043: linking a new primary replaces the old one, and an ended link stays as history.
func TestGuardianPrimaryAndEndedLink(t *testing.T) {
	t.Parallel()
	a := newPeopleAPI(t, value.NewID(), true)
	child := a.createChild("MI1")
	mother := a.guardian(child, "Ibu Contoh", "mother", "")
	father := a.guardian(child, "Ayah Contoh", "father", "")
	links := a.children(child, "")
	if len(links) != 2 || links[0].GuardianID != father.ID || !links[0].IsPrimary || links[1].IsPrimary {
		t.Fatalf("primary after linking the father: %+v", links)
	}

	end := "/guardian-links/" + links[0].ID.String() + "/end"
	match := fmt.Sprintf("%q", fmt.Sprint(links[0].Version))
	a.want(a.do("POST", end, "", `"99"`, `{"reason":"Salah hubungan"}`), 412, "version-conflict")
	a.want(a.do("POST", end, "", match, `{"reason":"Salah hubungan"}`), 200, "endedAt")
	open := a.children(child, "")
	if len(open) != 1 || open[0].GuardianID != mother.ID || open[0].IsPrimary {
		t.Fatalf("active links after the end: %+v", open)
	}
	all := a.children(child, "?includeEnded=true")
	if len(all) != 2 {
		t.Fatalf("%d links with history, want 2", len(all))
	}
	for _, l := range all {
		if l.IsPrimary || (l.GuardianID == father.ID) != (l.EndedAt != nil) {
			t.Fatalf("history row %+v", l)
		}
	}
	a.want(a.do("POST", end, "", fmt.Sprintf("%q", fmt.Sprint(links[0].Version+1)), `{"reason":"Salah hubungan"}`), 409, "link-ended")
	a.want(a.do("GET", "/guardians/"+father.ID.String(), "", "", ""), 404, "not-found")

	var events int
	if err := a.d.Owner.QueryRow(t.Context(), "SELECT count(*) FROM people.outbox WHERE name='people.guardian_unlinked'").Scan(&events); err != nil || events != 1 {
		t.Fatalf("%d guardian_unlinked events (%v), want 1", events, err)
	}
}

// A retry with the same Idempotency-Key answers with the first result, so a lost response never records a guardian or a
// link twice. The stored key keeps no identifier.
func TestGuardianRequestsReplay(t *testing.T) {
	t.Parallel()
	mi, mts := value.NewID(), value.NewID()
	a := newPeopleAPI(t, mi, true)
	child := a.createChild("MI1")
	body := fmt.Sprintf(`{"fullName":"Wati Contoh","nik":%q,"link":{"studentId":%q,"relationship":"mother","isPrimary":true}}`, parentNIK, child)
	key := value.NewID().String()
	var first, again familyGuardian
	a.read(a.do("POST", "/guardians", key, "", body), 201, &first)
	a.read(a.do("POST", "/guardians", key, "", body), 201, &again)
	if first.ID != again.ID || len(a.children(child, "")) != 1 {
		t.Fatalf("the retry returned %s with %d links, want %s once", again.ID, len(a.children(child, "")), first.ID)
	}
	a.want(a.do("POST", "/guardians", key, "", strings.Replace(body, "Wati", "Sari", 1)), 422, "idempotency-key-reused")

	a.as(mts, "operator")
	path := "/students/" + a.createChild("MTS1").String() + "/guardians"
	link := fmt.Sprintf(`{"matchToken":%q,"relationship":"mother","isPrimary":true}`, a.matchToken(fmt.Sprintf(`{"nik":%q}`, parentNIK)))
	key = value.NewID().String()
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { results <- a.do("POST", path, key, "", link) }()
	}
	var one, two familyLink
	a.read(<-results, 201, &one)
	a.read(<-results, 201, &two)
	if one.ID != two.ID {
		t.Fatalf("two sends of one request made links %s and %s", one.ID, two.ID)
	}
	var events, keys int
	if err := a.d.Owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM people.outbox WHERE name='people.guardian_linked'),
 (SELECT count(*) FROM people.idempotency WHERE response::text LIKE '%32012345%')`).Scan(&events, &keys); err != nil || events != 2 || keys != 0 {
		t.Fatalf("%d link events and %d keys with a NIK (%v), want 2 and 0", events, keys, err)
	}
}
