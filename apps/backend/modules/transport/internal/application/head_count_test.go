package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/transport/internal/domain"
)

func TestEveryRiderCounted(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		riders := rapid.SliceOfN(rapid.SampledFrom([]string{"waiting", "board", "absent", "alight", "reset"}), 1, 75).Draw(t, "passengers")
		trip := d.ShuttleRoute{Trip: &d.ShuttleTrip{Began: now}}
		safe := true
		for _, state := range riders {
			id := value.NewID()
			trip.Trip.Roll = append(trip.Trip.Roll, d.Riding{StudentID: id})
			mark := func(event string) {
				if err := trip.Mark(d.RiderMark{StudentID: id, Event: event, Observed: now}, now); err != nil {
					t.Fatal(err)
				}
			}
			if state == "absent" {
				mark("absent")
			} else if state != "waiting" {
				mark("board")
				if state != "board" {
					mark(state)
				}
			}
			safe = safe && (state == "absent" || state == "alight")
		}
		if trip.Finish(d.ShuttleCheck{}, now) == nil {
			t.Fatal("skipped sweep")
		}
		if (trip.Finish(d.ShuttleCheck{Swept: true}, now) == nil) != safe {
			t.Fatal("unsafe count")
		}
	})
}

func TestRidingOrder(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	id := value.NewID()
	trip := d.ShuttleRoute{Trip: &d.ShuttleTrip{Began: now, Roll: []d.Riding{{StudentID: id}}}}
	for _, tc := range []struct {
		event  string
		offset time.Duration
		want   bool
	}{
		{"board", -time.Hour, false}, {"board", time.Hour, false}, {"alight", 0, false}, {"absent", 0, true}, {"board", 0, false}, {"reset", 0, true},
		{"board", 0, true}, {"board", 0, false}, {"alight", -time.Second, false}, {"alight", 0, true}, {"absent", 0, false}, {"reset", 0, true},
	} {
		if (trip.Mark(d.RiderMark{StudentID: id, Event: tc.event, Observed: now.Add(tc.offset)}, now) == nil) != tc.want {
			t.Fatalf("unexpected %s", tc.event)
		}
	}
}
