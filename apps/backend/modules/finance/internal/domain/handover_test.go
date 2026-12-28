package domain

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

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
		{"cancel", "open", counter, day, nil},
		{"cancel", "open", CashActor{Staff: value.NewID(), Collector: true}, day, ErrForbidden},
		{"cancel", "open", holder, day, nil},
	} {
		h := Handover{Holder: holder.Staff, Creator: value.NewID(), On: day, State: tc.state, Version: 1, Expected: 5000}
		err := h.Check(tc.actor, HandoverCommand{Action: tc.action, Note: "Jumlah keliru", Version: 1}, tc.date)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s %s: %v, want %v", tc.action, tc.state, err, tc.want)
		}
		for _, a := range []CashActor{holder, counter, {Principal: true}, {Board: true}} {
			expected, diff := h.VisibleAmounts(a)
			if (expected == nil) != (h.State == "open" || a.Board || h.State == "disputed" && a.Staff != h.Holder) || diff != nil {
				t.Errorf("visibility %s for %+v", h.State, a)
			}
		}
	}
}

// A downward correction larger than the expected amount would overdraw custody (BR-005).
func TestHandoverCorrectionCannotOverdraw(t *testing.T) {
	h := Handover{Expected: 5000, State: "disputed", Version: 2, Counts: []CashCount{{Amount: 1000}}}
	err := h.Apply(CashActor{}, HandoverCommand{Action: "correct", Amount: 0}, 9000, time.Time{})
	if !errors.Is(err, ErrCashShort) || h.Expected != 5000 {
		t.Fatalf("overdraw %v expected %d", err, h.Expected)
	}
}

func TestResolveRequiresDisputeAndNote(t *testing.T) {
	h := Handover{Holder: value.NewID(), State: "disputed", Expected: 100, Counts: []CashCount{{Amount: 90}}, Version: 2}
	a := CashActor{Staff: value.NewID(), Treasurer: true}
	c := HandoverCommand{Action: "resolve", Version: 2, Note: "          "}
	if err := h.Check(a, c, h.On); !errors.Is(err, ErrCashInvalid) {
		t.Fatal(err)
	}
	c.Note = "Jumlah telah diperiksa"
	if err := h.Check(CashActor{Staff: value.NewID(), Collector: true}, c, h.On); !errors.Is(err, ErrForbidden) {
		t.Fatal(err)
	}
	h.State = "open"
	if err := h.Check(a, c, h.On); !errors.Is(err, ErrNotDisputed) {
		t.Fatal(err)
	}
}

func TestCreatorCannotCount(t *testing.T) {
	h := Handover{Creator: value.NewID(), Holder: value.NewID(), State: "open"}
	if err := h.Check(CashActor{Staff: h.Creator, Treasurer: true}, HandoverCommand{Action: "count"}, h.On); !errors.Is(err, ErrSelfCount) {
		t.Fatalf("creator counted: %v", err)
	}
}

func TestCreatorCannotResolve(t *testing.T) {
	h := Handover{
		Creator:  value.NewID(),
		Holder:   value.NewID(),
		State:    "disputed",
		Expected: 15000,
		Counts:   []CashCount{{Amount: 10000}},
		Version:  2,
	}
	cmd := HandoverCommand{Action: "resolve", Version: 2, Note: "Selisih sudah diperiksa"}
	for _, a := range []CashActor{
		{Staff: h.Creator, Treasurer: true},
		{Staff: h.Creator, Principal: true},
	} {
		if err := h.Check(a, cmd, h.On); !errors.Is(err, ErrSelfCount) {
			t.Fatalf("creator resolved as %+v: %v, want %v", a, err, ErrSelfCount)
		}
	}
	if err := h.Check(CashActor{Staff: value.NewID(), Treasurer: true}, cmd, h.On); err != nil {
		t.Fatalf("independent treasurer refused: %v", err)
	}
}

func TestHandoverDisputedEventOmitsAmounts(t *testing.T) {
	ev := HandoverDisputedV1{
		SchemaVersion: 1,
		UnitID:        value.NewID(),
		HandoverID:    value.NewID(),
		HolderStaffID: value.NewID(),
		CountedBy:     value.NewID(),
	}
	raw, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"expected_amount", "counted_amount"} {
		if _, found := fields[forbidden]; found {
			t.Fatalf("HandoverDisputedV1 leaked %s: %s", forbidden, raw)
		}
	}
}

func TestHandoverMustCount(t *testing.T) {
	holder := CashActor{Staff: value.NewID(), Collector: true}
	creator := CashActor{Staff: value.NewID(), Treasurer: true}
	first := CashActor{Staff: value.NewID(), Treasurer: true}
	second := CashActor{Staff: value.NewID(), Principal: true}
	board := CashActor{Board: true}
	base := Handover{Holder: holder.Staff, Creator: creator.Staff, Expected: 15000}

	open := base
	open.State = "open"
	for name, tc := range map[string]struct {
		actor CashActor
		want  bool
	}{
		"holder":    {holder, false},
		"creator":   {creator, false},
		"board":     {board, false},
		"treasurer": {first, true},
		"principal": {second, true},
	} {
		if got := open.MustCount(tc.actor); got != tc.want {
			t.Errorf("open %s: MustCount = %v, want %v", name, got, tc.want)
		}
	}

	disputed := base
	disputed.State = "disputed"
	disputed.Counts = []CashCount{{Amount: 10000, Staff: first.Staff}}
	if !disputed.MustCount(first) || !disputed.MustCount(second) {
		t.Fatal("first counter and second counter must both still recount")
	}
	if disputed.MustCount(holder) || disputed.MustCount(creator) || disputed.MustCount(board) {
		t.Fatal("holder, creator and board never recount")
	}
	disputed.Counts = append(disputed.Counts, CashCount{Amount: 12000, Staff: second.Staff})
	if disputed.MustCount(second) {
		t.Fatal("second counter already recounted")
	}
	if !disputed.MustCount(first) {
		t.Fatal("first counter has not recounted yet")
	}
	disputed.RecountWindowClosed = true
	if disputed.MustCount(first) {
		t.Fatal("recount window closed")
	}
	for _, state := range []string{"closed", "closed_short", "closed_over", "cancelled"} {
		done := base
		done.State = state
		if done.MustCount(first) || done.MustCount(second) {
			t.Errorf("%s: MustCount should be false", state)
		}
	}
}
