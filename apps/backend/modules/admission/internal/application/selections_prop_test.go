package application

import (
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// BR-001 and the rule that a waiting reserve goes first, for any wave.
func TestRankNeverOverfillsAWave(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		wave := d.Intake{Seats: rapid.Int32Range(1, 20).Draw(t, "seats"), Order: d.ByNumber}
		wave.Counts = d.Counts{Offered: rapid.Int32Range(0, 8).Draw(t, "offered"), Accepted: rapid.Int32Range(0, 8).Draw(t, "accepted"), Enrolled: rapid.Int32Range(0, 8).Draw(t, "enrolled"), Reserve: rapid.Int32Range(0, 5).Draw(t, "reserve")}
		all := make([]d.Application, rapid.IntRange(1, 30).Draw(t, "ready"))
		for i := range all {
			all[i] = d.Application{ID: value.NewID(), Number: int32(len(all) - i), Status: d.Registered, Version: 1}
		}
		rows, err := d.Rank(wave, all, nil)
		if err != nil || len(rows) != len(all) {
			t.Fatalf("%d rows, %v", len(rows), err)
		}
		var offered, last int32
		for _, r := range rows {
			number := all[slices.IndexFunc(all, func(a d.Application) bool { return a.ID == r.Application })].Number
			if number < last || r.Result == d.Offered && offered+1 != r.Place {
				t.Fatalf("number %d in place %d after %d", number, r.Place, last)
			}
			last = number
			if r.Result == d.Offered {
				offered++
			}
		}
		if offered > 0 && wave.Counts.Held()+wave.Counts.Reserve+offered > wave.Seats {
			t.Fatalf("%d offers beside %+v for %d seats", offered, wave.Counts, wave.Seats)
		}
	})
}
