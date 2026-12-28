package application

import (
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

// AC-001. Compare a rolling intake with a head count on every affected day.
func TestRollingIntakeRespectsPlaces(t *testing.T) {
	t.Parallel()
	monday := value.DayOf(time.Date(2027, time.February, 1, 5, 0, 0, 0, time.UTC))
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.Int32Range(1, 5).Draw(t, "places")
		c := d.Cohort{Starts: monday, Places: &n}
		start := rapid.IntRange(0, 14).Draw(t, "start")
		learners := make([]d.Learner, rapid.IntRange(1, 12).Draw(t, "size"))
		for i := range learners {
			in := rapid.IntRange(0, 14).Draw(t, "joined")
			l := d.Learner{Joined: monday.AddDays(in)}
			if rapid.Bool().Draw(t, "left") {
				left := monday.AddDays(rapid.IntRange(in, 14).Draw(t, "until"))
				l.Left = &left
			}
			learners[i] = l
		}
		full := false
		for day := start; day <= 14; day++ {
			var present int32
			for _, l := range learners {
				if l.In(monday.AddDays(day)) {
					present++
				}
			}
			full = full || present >= n
		}
		err := c.Admit(learners, value.NewID(), monday.AddDays(start))
		if errors.Is(err, d.ErrFull) != full {
			t.Fatalf("join on day %d with %d places, full = %v, got %v", start, n, full, err)
		}
	})
}

// A learner is measured only on the sessions held while they were in the group (AC-004, BR-001).
func TestProgressCountsOnlyTheLearnersOwnDays(t *testing.T) {
	t.Parallel()
	monday := value.DayOf(time.Date(2027, time.February, 1, 5, 0, 0, 0, time.UTC))
	rapid.Check(t, func(t *rapid.T) {
		l := d.Learner{ID: value.NewID(), Joined: monday.AddDays(rapid.IntRange(0, 30).Draw(t, "joined"))}
		if rapid.Bool().Draw(t, "left") {
			left := l.Joined.AddDays(rapid.IntRange(0, 30).Draw(t, "stayed"))
			l.Left = &left
		}
		p := d.Programme{Kind: d.PaketB, Share: rapid.Int32Range(1, 100).Draw(t, "share")}
		marks := d.Marks{}
		count := rapid.IntRange(0, 25).Draw(t, "sessions")
		sessions := make([]d.Session, 0, count)
		var held, attended int32
		for range count {
			s := d.Session{ID: value.NewID(), Day: monday.AddDays(rapid.IntRange(0, 60).Draw(t, "day")), Minutes: 80, Mode: d.FaceToFace,
				Version: rapid.Int32Range(0, 1).Draw(t, "recorded"), Cancelled: rapid.Bool().Draw(t, "cancelled")}
			status := rapid.SampledFrom([]string{d.Present, d.Excused, d.Absent}).Draw(t, "status")
			marks[s.ID] = map[value.ID]string{l.ID: status}
			sessions = append(sessions, s)
			if s.Version > 0 && !s.Cancelled && !s.Day.Before(l.Joined) && (l.Left == nil || s.Day.Before(*l.Left)) {
				held++
				if status == d.Present {
					attended++
				}
			}
		}
		got := p.Follow(l, sessions, marks)
		if got.Held != held || got.Attended != attended {
			t.Fatalf("counted %d of %d, want %d of %d", got.Attended, got.Held, attended, held)
		}
		// Two hours of 40 minutes face to face make 2 credits.
		if got.CreditTenths != attended*20 {
			t.Fatalf("%d tenths of a credit for %d sessions", got.CreditTenths, attended)
		}
		if enough := held > 0 && attended*100 >= p.Share*held; p.Attended(got) != enough {
			t.Fatalf("attended enough: %t with %d of %d and %d%%", !enough, attended, held, p.Share)
		}
	})
}
