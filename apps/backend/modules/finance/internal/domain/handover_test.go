package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestHandoverChecks(t *testing.T) {
	day := value.Today(value.SystemClock{})
	holder := CashActor{Staff: value.NewID(), Treasurer: true}
	counter := CashActor{Staff: value.NewID(), Treasurer: true}
	for _, tc := range []struct {
		action, state string
		actor         CashActor
		date          value.Date
		want          error
	}{
		{"count", "open", holder, day, ErrSelfCount},
		{"count", "open", counter, day, nil},
		{"count", "open", CashActor{Principal: true}, day, nil},
		{"count", "open", CashActor{Staff: value.NewID(), Collector: true}, day, ErrForbidden},
		{"correct", "disputed", CashActor{Staff: value.NewID(), Collector: true}, day, ErrForbidden},
		{"count", "disputed", counter, day.AddDays(1), ErrWindow},
		{"correct", "disputed", counter, day, ErrForbidden},
		{"correct", "disputed", holder, day, nil},
		{"correct", "disputed", holder, day.AddDays(1), ErrWindow},
		{"correct", "open", holder, day, ErrWindow},
		{"cancel", "disputed", holder, day, ErrNotOpen},
		{"cancel", "open", counter, day, ErrForbidden},
		{"cancel", "open", holder, day, nil},
	} {
		h := Handover{Holder: holder.Staff, On: day, State: tc.state, Version: 1, Expected: 5000}
		err := h.Check(tc.actor, HandoverCommand{Action: tc.action, Note: "Jumlah keliru", Version: 1}, tc.date)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s %s: %v, want %v", tc.action, tc.state, err, tc.want)
		}
		for _, a := range []CashActor{holder, counter, {Principal: true}, {Board: true}} {
			expected, diff := h.VisibleAmounts(a)
			if (expected == nil) != (h.State == "open" || a.Board) || diff != nil {
				t.Errorf("visibility %s for %+v", h.State, a)
			}
		}
	}
}
