package domain_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// errorLike matches a named reason, or any field error for a field error.
func errorLike(got, want error) bool {
	if _, ok := errors.AsType[*d.FieldError](want); ok {
		_, ok = errors.AsType[*d.FieldError](got)
		return ok
	}
	return errors.Is(got, want)
}

// A key that is used again for anything else is never taken for a repeated request.
func TestSameRequest(t *testing.T) {
	t.Parallel()
	student, other, stall, item := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	base := d.Movement{Kind: d.Sale, Student: &student, Stall: &stall, Staff: value.NewID(), Amount: 3000, Lines: []d.Line{{Item: &item, Price: 3000, Quantity: 1}}}
	if again := base; !base.SameAs(again) {
		t.Fatal("the same request was not recognised")
	}
	for name, change := range map[string]func(*d.Movement){
		"pupil":  func(m *d.Movement) { m.Student = &other },
		"stall":  func(m *d.Movement) { m.Stall = &other },
		"kind":   func(m *d.Movement) { m.Kind = d.Need },
		"amount": func(m *d.Movement) { m.Amount++ },
		"staff":  func(m *d.Movement) { m.Staff = other },
		"note":   func(m *d.Movement) { m.Note = "x" },
		"via":    func(m *d.Movement) { m.Via = d.Bank },
		"lines":  func(m *d.Movement) { m.Lines = []d.Line{{Item: &item, Price: 1500, Quantity: 2}} },
	} {
		changed := base
		change(&changed)
		if base.SameAs(changed) {
			t.Errorf("another %s was taken for the same request", name)
		}
	}
}
