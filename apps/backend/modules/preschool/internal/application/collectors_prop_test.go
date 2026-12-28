package application

import (
	"errors"
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

// BR-001: whoever is allowed is a verified guardian, or holds a permit that covers the day from a verified guardian.
func TestNobodyElseMayCollect(t *testing.T) {
	t.Parallel()
	today := value.DayOf(time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC))
	rapid.Check(t, func(r *rapid.T) {
		guardians := make([]d.Guardian, rapid.IntRange(0, 4).Draw(r, "guardians"))
		for i := range guardians {
			guardians[i] = d.Guardian{ID: value.NewID(), Verified: rapid.Bool().Draw(r, "verified")}
		}
		permits := make([]d.Permit, rapid.IntRange(0, 6).Draw(r, "permits"))
		for i := range permits {
			first := today.AddDays(rapid.IntRange(-3, 3).Draw(r, "first"))
			permits[i] = d.Permit{ID: value.NewID(), Guardian: value.NewID(), First: first, Last: first.AddDays(rapid.IntRange(0, 3).Draw(r, "days")), Withdrawn: rapid.Bool().Draw(r, "withdrawn")}
			if len(guardians) > 0 && rapid.Bool().Draw(r, "linked") {
				permits[i].Guardian = guardians[rapid.IntRange(0, len(guardians)-1).Draw(r, "giver")].ID
			}
		}
		allowed := d.MayCollect(guardians, permits, today)
		verified := func(id value.ID) bool {
			return slices.ContainsFunc(guardians, func(g d.Guardian) bool { return g.ID == id && g.Verified })
		}
		for _, g := range guardians {
			_, err := d.Choose(allowed, &g.ID, nil, false)
			if (err == nil) != g.Verified {
				r.Fatalf("guardian verified=%v: %v", g.Verified, err)
			}
		}
		for _, p := range permits {
			want := verified(p.Guardian) && !p.Withdrawn && !today.Before(p.First) && !p.Last.Before(today)
			if _, err := d.Choose(allowed, nil, &p.ID, true); (err == nil) != want {
				r.Fatalf("permit %+v: %v, want allowed %v", p, err, want)
			}
			if _, err := d.Choose(allowed, nil, &p.ID, false); want && !errors.Is(err, d.ErrUnchecked) {
				r.Fatalf("without the identity check: %v", err)
			}
		}
	})
}
