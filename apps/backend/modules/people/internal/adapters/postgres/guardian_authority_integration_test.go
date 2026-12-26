//go:build integration

package postgres_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestGuardianAuthorityFromDocument proves FR-072 for an operator who saw the original paper: it verifies, shows what
// was seen, leaves the list of guardians to check, and stops counting once revoked.
func TestGuardianAuthorityFromDocument(t *testing.T) {
	t.Parallel()
	a := newPeopleAPI(t, value.NewID(), true)
	child := a.createChild("A1")
	w := a.post("/guardians", fmt.Sprintf(`{"fullName":"Synthetic Parent","link":{"studentId":"%s","relationship":"mother","isPrimary":true}}`, child))
	a.want(w, 201, "unverified")
	var g struct {
		ID    value.ID
		Links []struct{ ID value.ID }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &g); err != nil || len(g.Links) != 1 {
		t.Fatalf("guardian link: %v", err)
	}
	link := "/guardian-links/" + g.Links[0].ID.String()
	patch := func(version int, body string) (int, string) {
		t.Helper()
		r := a.do("PATCH", link, value.NewID().String(), fmt.Sprintf(`"%d"`, version), body)
		return r.Code, r.Body.String()
	}
	waiting := func(want bool) {
		t.Helper()
		r := a.do("GET", "/guardians?authority=unverified", "", "", "")
		if r.Code != 200 || strings.Contains(r.Body.String(), g.ID.String()) != want {
			t.Fatalf("guardians to check hold this one = %v, want %v: %d %s", !want, want, r.Code, r.Body)
		}
	}
	waiting(true)

	for name, body := range map[string]string{
		"no proof":              `{"basis":"parental_authority","validFrom":"2025-01-01"}`,
		"no day":                `{"basis":"parental_authority","document":"family_card","validFrom":"2025-01-01"}`,
		"both proofs":           fmt.Sprintf(`{"basis":"parental_authority","evidenceRef":"%s","document":"family_card","seenOn":"2025-01-01","validFrom":"2025-01-01"}`, value.NewID()),
		"seen in the future":    `{"basis":"parental_authority","document":"family_card","seenOn":"2999-01-01","validFrom":"2025-01-01"}`,
		"guardian by birth":     `{"basis":"legal_guardianship","document":"birth_certificate","seenOn":"2025-01-01","validFrom":"2025-01-01"}`,
		"ends before it starts": `{"basis":"legal_guardianship","document":"court_order","seenOn":"2025-01-01","validFrom":"2025-01-01","validUntil":"2025-01-01"}`,
	} {
		if code, out := patch(1, `{"authority":`+body+`}`); code != 422 {
			t.Errorf("%s: %d %s, want 422", name, code, out)
		}
	}
	waiting(true)

	code, out := patch(1, `{"authority":{"basis":"parental_authority","document":"family_card","seenOn":"2025-01-02","validFrom":"2025-01-02"}}`)
	if code != 200 || !strings.Contains(out, `"authorityStatus":"verified"`) || !strings.Contains(out, `"authorityDocument":"family_card"`) || !strings.Contains(out, "authorityCheckedAt") {
		t.Fatalf("verify: %d %s", code, out)
	}
	waiting(false)
	var kept int
	if err := a.d.Owner.QueryRow(t.Context(), `SELECT count(*) FROM people.guardian_evidence WHERE document='family_card' AND seen_on='2025-01-02'`).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("evidence rows = %d (%v), want only the accepted one", kept, err)
	}

	code, out = patch(2, `{"revokeAuthority":true}`)
	if code != 200 || !strings.Contains(out, `"authorityStatus":"revoked"`) || strings.Contains(out, "authorityDocument") || strings.Contains(out, "authorityCheckedAt") {
		t.Fatalf("revoke: %d %s", code, out)
	}
	waiting(true)
}
