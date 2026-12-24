package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func refusedField(t *testing.T, err error, want string) {
	t.Helper()
	var f *FieldError
	if !errors.As(err, &f) || f.Field != want {
		t.Errorf("error = %v, want field %s", err, want)
	}
}

func TestPolicyClean(t *testing.T) {
	id := value.NewID()
	p, err := Policy{
		Rules: []Rule{{ID: id, Title: " Terlambat ", Points: 5}, {Title: "Membolos"}},
		Steps: []Step{{Points: 50, Action: "Panggil wali"}, {Points: 20, Action: " Teguran "}},
	}.Clean()
	if err != nil || p.Rules[0].ID != id || p.Rules[0].Title != "Terlambat" || p.Rules[1].ID == (value.ID{}) || p.Steps[0].Action != "Teguran" {
		t.Fatalf("policy = %+v, %v", p, err)
	}
	for want, bad := range map[string]Policy{
		"body.rules[0].title": {Rules: []Rule{{Title: " "}}},
		"body.rules[1].title": {Rules: []Rule{{Title: "Bolos"}, {Title: "bolos"}}},
		"body.rules[1].id":    {Rules: []Rule{{ID: id, Title: "A"}, {ID: id, Title: "B"}}},
		"body.steps":          {Steps: []Step{{Points: 5, Action: "A"}, {Points: 5, Action: "B"}}},
	} {
		_, err := bad.Clean()
		refusedField(t, err, want)
	}
}

func TestConclude(t *testing.T) {
	by, at := value.NewID(), time.Now()
	_, err := Incident{}.Conclude(Confirmed, " ", by, at, true)
	refusedField(t, err, "body.guidance")
	_, err = Incident{}.Conclude(Referred, "", by, at, false)
	refusedField(t, err, "body.outcome")
	done, err := Incident{}.Conclude(Confirmed, "Datang lebih pagi", by, at, false)
	if err != nil || done.Open() || *done.ConcludedBy != by {
		t.Fatalf("concluded = %+v, %v", done, err)
	}
	if _, err := done.Conclude(Unfounded, "", by, at, false); !errors.Is(err, ErrConcluded) {
		t.Errorf("a homeroom teacher changes a conclusion: %v", err)
	}
	if again, err := done.Conclude(Unfounded, "", by, at, true); err != nil || again.Outcome != Unfounded {
		t.Errorf("a principal cannot change a conclusion: %v", err)
	}
}
