package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

var first = value.DayOf(time.Date(2027, time.January, 4, 5, 0, 0, 0, time.UTC))

func placement() d.Placement {
	return d.Placement{ID: value.NewID(), Student: value.NewID(), Mentor: "Pak Joko", Starts: first, Ends: first.AddDays(30), Mode: d.Onsite}
}

func covers(p d.Placement, on value.Date) bool { return !on.Before(p.Starts) && !on.After(p.Ends) }

// AC-002: two placements clash exactly when they share a day.
func TestClashesMeansASharedDay(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		draw := func(name string) d.Placement {
			p := placement()
			p.Starts = first.AddDays(rapid.IntRange(0, 20).Draw(t, name+" starts"))
			p.Ends = p.Starts.AddDays(rapid.IntRange(0, 10).Draw(t, name+" lasts"))
			return p
		}
		a, b := draw("a"), draw("b")
		b.Student = a.Student
		b.Cancelled = rapid.Bool().Draw(t, "cancelled")
		shared := false
		for i := range 31 {
			on := first.AddDays(i)
			shared = shared || covers(a, on) && covers(b, on)
		}
		if got, want := a.Clashes([]d.Placement{b}), shared && !b.Cancelled; got != want {
			t.Fatalf("%v–%v and %v–%v clash: %v", a.Starts, a.Ends, b.Starts, b.Ends, got)
		}
		if a.Clashes([]d.Placement{a}) {
			t.Fatal("a placement clashes with itself")
		}
	})
}

// AC-003: what Writable offers is exactly what Write accepts.
func TestWritableDaysAreTheOnesWriteTakes(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		p := placement()
		p.Cancelled, p.Assessed = rapid.Bool().Draw(t, "cancelled"), rapid.Bool().Draw(t, "assessed")
		today := first.AddDays(rapid.IntRange(-5, 45).Draw(t, "today"))
		read := d.Entry{Day: first.AddDays(rapid.IntRange(0, 30).Draw(t, "read")), Version: 1, Read: true}
		offered := map[value.Date]bool{}
		for _, day := range p.Writable([]d.Entry{read}, today) {
			offered[day] = true
		}
		for i := -10; i < 50; i++ {
			day := first.AddDays(i)
			before := d.Entry{}
			if day == read.Day {
				before = read
			}
			_, err := p.Write(before, d.Entry{Day: day, Status: "present", Text: "Merakit", Version: before.Version}, today)
			if (err == nil) != offered[day] {
				t.Fatalf("%v on %v: offered %v, got %v", day, today, offered[day], err)
			}
			if err == nil && (day.After(today) || day.Before(today.AddDays(-d.JournalDays))) {
				t.Fatalf("%v written on %v", day, today)
			}
		}
	})
}
