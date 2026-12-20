package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type fakeCloses struct {
	application.DayCloseStore
	called bool
}

func (f *fakeCloses) ChangeDayClose(context.Context, domain.CashActor, application.DayCloseCommand) (domain.DayClose, bool, error) {
	f.called = true
	return domain.DayClose{}, false, nil
}

type fixedDenominations []domain.Denomination

func (d fixedDenominations) Denominations(context.Context, value.Date) ([]domain.Denomination, error) {
	return d, nil
}

type missingDenominations struct{}

func (missingDenominations) Denominations(context.Context, value.Date) ([]domain.Denomination, error) {
	return nil, domain.ErrUnavailable
}

func TestDayCloseChange(t *testing.T) {
	note := domain.Denomination{Value: 5000, Form: "note"}
	counts := []domain.DenominationCount{{Denomination: note, Quantity: 2}}
	for _, tc := range []struct {
		name   string
		role   string
		den    application.Denominations
		action string
		want   error
	}{
		{"treasurer counts", "treasurer", fixedDenominations{note}, "create", nil},
		{"principal cannot count", "principal", fixedDenominations{note}, "create", domain.ErrForbidden},
		{"teacher cannot lock", "homeroom_teacher", fixedDenominations{note}, "lock", domain.ErrForbidden},
		{"setting not served", "treasurer", missingDenominations{}, "create", domain.ErrUnavailable},
		{"no setting at all", "treasurer", nil, "recount", domain.ErrUnavailable},
		{"lock needs no denominations", "treasurer", nil, "lock", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeCloses{}
			s := application.DayCloses{Roles: cashRoles{value.NewID(), tc.role}, Store: f, Denominations: tc.den}
			ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Write: true})
			_, _, err := s.Change(ctx, application.DayCloseCommand{Action: tc.action, Counts: counts})
			if !errors.Is(err, tc.want) || f.called != (tc.want == nil) {
				t.Errorf("%v called=%v, want %v", err, f.called, tc.want)
			}
		})
	}
}

// FR-018: whatever the school week, the next posting day is a school day after the lock and the first one.
func TestNextSchoolDayIsTheFirstSchoolDayAfterTheLock(t *testing.T) {
	start, err := value.ParseDate("2027-01-01")
	if err != nil {
		t.Fatal(err)
	}
	rapid.Check(t, func(t *rapid.T) {
		week := rapid.SliceOfNDistinct(rapid.Int32Range(1, 7), 1, 7, func(d int32) int32 { return d }).Draw(t, "week")
		locked := start.AddDays(rapid.IntRange(0, 3000).Draw(t, "offset"))
		next := domain.NextSchoolDay(locked, week)
		isSchoolDay := func(d value.Date) bool {
			iso := int(d.Weekday())
			if iso == 0 {
				iso = 7
			}
			return slices.ContainsFunc(week, func(w int32) bool { return int(w) == iso })
		}
		if !next.After(locked) || !isSchoolDay(next) {
			t.Fatalf("%s after %s is not a later school day of %v", next, locked, week)
		}
		for d := locked.AddDays(1); d.Before(next); d = d.AddDays(1) {
			if isSchoolDay(d) {
				t.Fatalf("%s is a school day before %s", d, next)
			}
		}
	})
}
