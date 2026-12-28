//go:build integration

package postgres_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type pinView struct {
	PINStatus      string     `json:"pinStatus"`
	PINLockedUntil *time.Time `json:"pinLockedUntil"`
}

// AC-046, AC-049 and AC-051 through the API: the PIN rules, one lock for every unit, and an in-person reset.
func TestGuardianPINOverHTTP(t *testing.T) {
	t.Parallel()
	mi, tk := value.NewID(), value.NewID()
	a := newPeopleAPI(t, mi, true)
	g := a.guardian(a.createChild("MI1"), "Wati Contoh", "mother", fmt.Sprintf(`"nik":%q,`, parentNIK))
	path := "/guardians/" + g.ID.String()
	private := func(w *httptest.ResponseRecorder) *httptest.ResponseRecorder {
		t.Helper()
		for _, pin := range []string{"123456", "000000", "530219", "530218", "530299", "12345\""} {
			if strings.Contains(w.Body.String(), pin) {
				t.Fatal("a response repeats the PIN")
			}
		}
		return w
	}
	send := func(suffix, pin, confirmation, extra string) *httptest.ResponseRecorder {
		return private(a.post(path+"/pin"+suffix, fmt.Sprintf(`{"pin":%q,"pinConfirmation":%q%s}`, pin, confirmation, extra)))
	}
	state := func() (v pinView) {
		t.Helper()
		a.read(a.do("GET", path, "", "", ""), 200, &v)
		return v
	}

	a.want(send("/reset", "530219", "530219", `,"identityCheck":"ktp"`), 409, "pin-not-set")
	a.want(send("", "123456", "123456", ""), 422, "pin-too-simple")
	a.want(send("", "000000", "000000", ""), 422, "pin-too-simple")
	a.want(send("", "12345", "12345", ""), 422, "validation-failed")
	a.want(send("", "530219", "530218", ""), 422, "pin-mismatch")
	if s := state(); s.PINStatus != "not_set" {
		t.Fatalf("PIN %s after refusals", s.PINStatus)
	}
	a.want(send("", "530219", "530219", ""), 200, `"active"`)
	a.want(send("", "530299", "530299", ""), 409, "pin-already-set")
	if err := a.people.VerifyGuardianPIN(a.ctx(), g.ID, "530219"); err != nil {
		t.Fatalf("a refused second PIN changed the first: %v", err)
	}

	a.as(tk, "teller")
	child := a.createChild("TK1")
	a.want(a.post("/students/"+child.String()+"/guardians", fmt.Sprintf(`{"matchToken":%q,"relationship":"mother","isPrimary":true}`, a.matchToken(fmt.Sprintf(`{"nik":%q}`, parentNIK)))), 201, "")
	var locked *people.ErrPINLocked
	for i := range 5 {
		if err := a.people.VerifyGuardianPIN(a.ctx(), g.ID, "530218"); errors.As(err, &locked) != (i == 4) {
			t.Fatalf("attempt %d: %v", i+1, err)
		}
	}
	a.as(mi, "operator")
	if err := a.people.VerifyGuardianPIN(a.ctx(), g.ID, "530219"); !errors.As(err, &locked) {
		t.Fatalf("a correct PIN in the MI while locked: %v", err)
	}
	s := state()
	if s.PINStatus != "locked" || s.PINLockedUntil == nil || !s.PINLockedUntil.Round(time.Millisecond).Equal(locked.Until.Round(time.Millisecond)) {
		t.Fatalf("the operator sees %+v, want a lock until %s", s, locked.Until)
	}
	if left := time.Until(locked.Until); left < 29*time.Minute || left > 30*time.Minute {
		t.Fatalf("locked for %s, want 30 minutes", left)
	}

	a.want(send("/reset", "530299", "530299", ""), 422, "validation-failed")
	a.want(send("/reset", "530299", "530299", `,"identityCheck":"ktp"`), 200, `"active"`)
	if s := state(); s.PINStatus != "active" || s.PINLockedUntil != nil {
		t.Fatalf("after the reset: %+v", s)
	}
	if err := a.people.VerifyGuardianPIN(a.ctx(), g.ID, "530299"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"people.guardian_pin_locked", "people.guardian_pin_reset"} {
		var n int
		if err := a.d.Owner.QueryRow(t.Context(), "SELECT count(*) FROM people.outbox WHERE name=$1", name).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%d %s events (%v), want 1", n, name, err)
		}
	}
	trail, err := json.Marshal(a.Trail.entries)
	if err != nil {
		t.Fatal(err)
	}
	last := a.Trail.entries[len(a.Trail.entries)-1]
	if last.Action != "people.guardian.reset_pin" || len(last.Changes) != 1 || !strings.Contains(string(last.Changes[0].New), "ktp") || strings.Contains(string(trail), "5302") {
		t.Fatalf("audit of the reset: %+v", last)
	}
}
