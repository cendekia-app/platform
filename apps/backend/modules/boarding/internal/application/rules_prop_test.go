package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

var noon = time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC)

// AC-004: whatever the state, the moment and the company, a child goes only with everything in order.
func TestNobodyGoesWithoutEverythingInOrder(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		now := noon.Add(time.Duration(rapid.IntRange(0, 20*24*60).Draw(t, "minutes later")) * time.Minute)
		l := d.Leave{
			State:   rapid.SampledFrom([]string{d.Asked, d.Approved, d.Refused, d.Cancelled, d.Outside, d.Returned}).Draw(t, "state"),
			Begins:  value.DayOf(noon).AddDays(rapid.IntRange(0, 20).Draw(t, "begins")),
			Due:     noon.Add(time.Duration(rapid.IntRange(0, 20*24*60).Draw(t, "due")) * time.Minute),
			Company: rapid.SampledFrom([]string{d.WithGuardian, d.WithNamed, d.Alone}).Draw(t, "company"),
		}
		if rapid.Bool().Draw(t, "somebody agreed") {
			l.Guardian = new(value.NewID())
		}
		if rapid.Bool().Draw(t, "a holiday") {
			l.Holiday = new(value.NewID())
		}
		verified, checked := rapid.Bool().Draw(t, "verified"), rapid.Bool().Draw(t, "checked")
		if l.MayGo(now, verified, checked) != nil {
			return
		}
		allowed := l.State == d.Approved || l.State == d.Asked && l.Holiday != nil
		inOrder := allowed && l.Guardian != nil && verified && now.Before(l.Due) && !value.DayOf(now).Before(l.Begins)
		if !inOrder || l.Company == d.WithNamed && !checked {
			t.Fatalf("goes at %s: %+v verified %t checked %t", now, l, verified, checked)
		}
	})
}

// AC-002: a change of a dormitory that is accepted leaves a bed for everybody who lives there.
func TestEveryResidentKeepsABed(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		before := d.Dormitory{Gender: "male"}
		taken := map[value.ID]int32{}
		for range rapid.IntRange(1, 5).Draw(t, "rooms") {
			r := d.Room{ID: value.NewID(), Beds: rapid.Int32Range(1, 6).Draw(t, "beds")}
			before.Rooms = append(before.Rooms, r)
			if n := rapid.Int32Range(0, r.Beds).Draw(t, "residents"); n > 0 {
				taken[r.ID] = n
			}
		}
		after := d.Dormitory{Gender: rapid.SampledFrom([]string{"male", "female"}).Draw(t, "gender"), Archived: rapid.Bool().Draw(t, "archived")}
		for _, r := range before.Rooms {
			if rapid.IntRange(0, 3).Draw(t, "stays") > 0 {
				after.Rooms = append(after.Rooms, d.Room{ID: r.ID, Beds: rapid.Int32Range(1, 6).Draw(t, "new beds")})
			}
		}
		if after.Replaces(before, taken) != nil {
			return
		}
		for room, residents := range taken {
			r, err := after.Room(room)
			if err != nil || r.Beds < residents || after.Gender != before.Gender {
				t.Fatalf("%d residents of %s have %+v: %v", residents, room, r, err)
			}
		}
	})
}
