package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestCoverAvailability(t *testing.T) {
	t.Parallel()
	day, err := value.ParseDate("2027-02-12")
	if err != nil {
		t.Fatal(err)
	}
	first, second, third := value.NewID(), value.NewID(), value.NewID()
	a := Cover{Day: day, Block: Block{Staff: first, First: 1, Last: 2, Weekday: 5}, Status: "regular"}
	b := Cover{Day: day, Block: Block{Staff: second, First: 2, Last: 3, Weekday: 5}, Status: "substitute", Replacement: third}
	rows := []Cover{a, b}
	for _, id := range []value.ID{first, second, third} {
		if a.Available(rows, id) {
			t.Error("offered a teacher already needed or absent")
		}
	}
	if !a.Available(rows, value.NewID()) {
		t.Error("free teacher missing")
	}
	if got := DayBlocks([]Block{b.Block}, rows, day.AddDays(7)); len(got) != 1 || got[0].Teacher() != second {
		t.Fatal("assignment repeated")
	}
	if err := CheckCover(nil, rows); err == nil {
		t.Fatal("removed a covered block")
	}
}
