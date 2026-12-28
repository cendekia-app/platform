package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
)

// AC-006: late are exactly the loans past their due date, whatever the loans.
func TestLateIsPastDue(t *testing.T) {
	day := value.DayOf(time.Date(2027, 2, 10, 5, 0, 0, 0, time.UTC))
	rapid.Check(t, func(t *rapid.T) {
		offsets := rapid.SliceOfN(rapid.IntRange(-500, 500), 0, 30).Draw(t, "due in days")
		open, late := make([]d.Loan, len(offsets)), int32(0)
		for i, n := range offsets {
			open[i].DueOn = day.AddDays(n)
			if n < 0 {
				late++
			}
			if got, want := open[i].LateDays(day), int32(max(-n, 0)); got != want {
				t.Fatalf("due in %d days: %d late, want %d", n, got, want)
			}
		}
		if s := d.Stand(open, day); int(s.Out) != len(offsets) || s.Late != late {
			t.Fatalf("standing %+v, want %d out and %d late", s, len(offsets), late)
		}
	})
}
