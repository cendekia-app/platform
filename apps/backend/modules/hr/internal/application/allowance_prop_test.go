package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

// AC-005: whatever is asked, approved, declined, revoked and withdrawn, annual leave never passes what the school grants,
// and two leaves that stand never share a day.
func TestAnnualLeaveNeverPassesTheAllowance(t *testing.T) {
	newYear, by := value.DayOf(time.Date(2027, 1, 1, 5, 0, 0, 0, time.UTC)), value.NewID()
	rapid.Check(t, func(t *rapid.T) {
		rules := d.LeaveRules{AnnualDays: rapid.Int32Range(12, 20).Draw(t, "annual days"), Version: 1}
		var all []d.Leave
		for range rapid.IntRange(1, 40).Draw(t, "steps") {
			if len(all) > 0 && rapid.Bool().Draw(t, "move one on") {
				i := rapid.IntRange(0, len(all)-1).Draw(t, "which")
				to := rapid.SampledFrom([]string{d.Approved, d.Declined, d.Revoked, d.Withdrawn}).Draw(t, "to")
				if to == d.Withdrawn && all[i].State == d.Requested {
					all[i].State = d.Withdrawn
				} else if next, err := all[i].Decide(to, "Catatan", by); to != d.Withdrawn && err == nil {
					all[i] = next
				}
			} else {
				first, days := rapid.IntRange(0, 300).Draw(t, "first day"), rapid.IntRange(1, 8).Draw(t, "days")
				l := d.Leave{ID: value.NewID(), Kind: rapid.SampledFrom([]string{d.Annual, "sick"}).Draw(t, "kind"), StartsOn: newYear.AddDays(first),
					EndsOn: newYear.AddDays(first + days - 1), Days: int32(days), State: d.Requested} //nolint:gosec // eight at most
				if l.Fits(all, rules.Allowance(d.Employment{}, all, l.StartsOn)) == nil {
					all = append(all, l)
				}
			}
			a := rules.Allowance(d.Employment{}, all, newYear)
			if a.Used > a.Days || a.Left() != a.Days-a.Used {
				t.Fatalf("allowance %+v", a)
			}
			held := map[value.Date]bool{}
			for _, l := range all {
				for day := l.StartsOn; l.Stands() && !day.After(l.EndsOn); day = day.AddDays(1) {
					if held[day] {
						t.Fatalf("two leaves hold %v", day)
					}
					held[day] = true
				}
			}
		}
	})
}
