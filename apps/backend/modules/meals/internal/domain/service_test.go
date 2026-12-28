package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestMealChecks(t *testing.T) {
	day, err := value.ParseDate("2027-01-03")
	if err != nil {
		t.Fatal(err)
	}
	if Monday(day).String() != "2026-12-28" || Monday(day.AddDays(1)) != day.AddDays(1) {
		t.Fatal("school week")
	}
	group := value.NewID()
	plan := MealPlan{Day: day, Slot: "lunch", Source: "mbg", Supplier: "SPPG", Menu: "Nasi", Alternative: "Sup", Classes: []ClassPortions{{Group: group, Count: Portions{3, 1}}}}
	names := map[value.ID]string{group: "VII"}
	var s MealService
	check := func(got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	check(s.Schedule(day, value.NewID(), plan, nil), ErrInvalid)
	missing := plan
	missing.Alternative = ""
	check(s.Schedule(day, value.NewID(), missing, names), ErrInvalid)
	check(s.Schedule(day, value.NewID(), plan, names), nil)
	if s.NeedsCheck(day.AddDays(1), group) || !s.NeedsCheck(day, group) {
		t.Fatal("day boundary")
	}
	r := MealReceipt{Arrived: Portions{3, 1}, Rejected: Portions{4, 0}, Check: "stop", Time: "11:40", Packaging: "Rusak", Notes: "Tolak"}
	check(s.Receive(day, r), ErrInvalid)
	r.Reference = "BA-01"
	check(s.Receive(day, r), ErrShortage)
	r.Rejected = r.Arrived
	check(s.Receive(day.AddDays(1), r), ErrStage)
	check(s.Receive(day, r), nil)
	r.Check = "pass"
	check(s.Receive(day, r), ErrStage)
	if s.NeedsCheck(day, group) {
		t.Fatal("stopped")
	}
	check(s.Handoff(day, MealHandoff{Group: group, Checked: true}), ErrStage)
	check(s.Cancel(MealCancellation{Reason: "Batal"}), ErrStage)
	check(s.Finish(MealReturn{Returns: "Semua", FollowUp: "Ganti"}), nil)
	check(s.Finish(MealReturn{}), ErrStage)
}
