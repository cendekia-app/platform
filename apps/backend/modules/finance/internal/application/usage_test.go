package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errDown = errors.New("down")

// fakeUsage stands in for the roles, roster, settings and store of one run.
type fakeUsage struct {
	roster.Homerooms
	channels   []string
	policyErr  error
	brokenUnit value.ID
	asked      []value.Date
	saved      []string
}

func (f *fakeUsage) MembersWithRole(ctx context.Context, _ string) ([]value.ID, error) {
	if scope, _ := tenancy.From(ctx); scope.Unit == f.brokenUnit {
		return nil, errDown
	}
	return nil, nil
}

func (f *fakeUsage) HomeroomsOn(_ context.Context, days []value.Date) ([]value.ID, error) {
	f.asked = append(f.asked, days...)
	return nil, nil
}

func (f *fakeUsage) Policy(_ context.Context, _ string, _ value.Date, out any) error {
	*out.(*[]string) = f.channels
	return f.policyErr
}

func (f *fakeUsage) RefreshUsage(ctx context.Context, week value.Date, _ time.Time, _ []value.ID, teachers func(context.Context, []value.Date) ([]value.ID, error)) error {
	if _, err := teachers(ctx, []value.Date{week}); err != nil {
		return err
	}
	f.saved = append(f.saved, week.String())
	return nil
}

func TestUsageRun(t *testing.T) {
	broken, healthy := value.NewID(), value.NewID()
	both := []string{"2027-01-04", "2027-01-11"}
	for _, tc := range []struct {
		name        string
		fake        fakeUsage
		saved       []string
		homeroomDay int
		wantErr     bool
	}{
		{"class deposits count the homeroom teachers", fakeUsage{channels: []string{"collective"}}, slices.Concat(both, both), 4, false},
		{"a teller-only school counts none", fakeUsage{channels: []string{"teller"}}, slices.Concat(both, both), 0, false},
		{"one failing school leaves the next one measured", fakeUsage{channels: []string{"collective"}, brokenUnit: broken}, both, 2, true},
		{"an unreadable setting saves no guess", fakeUsage{policyErr: errDown}, nil, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.fake
			// Sunday evening in Jakarta still belongs to the week that began on Monday the 11th.
			clock := value.FixedClock{T: time.Date(2027, 1, 17, 14, 0, 0, 0, time.UTC)}
			err := application.Usage{Clock: clock, Roles: &f, Roster: &f, Settings: &f, Store: &f}.Run(t.Context(), []entitlement.ActiveUnit{{Unit: broken}, {Unit: healthy}})
			if errors.Is(err, errDown) != tc.wantErr || (err != nil) != tc.wantErr {
				t.Fatalf("error %v, want one: %v", err, tc.wantErr)
			}
			if !slices.Equal(f.saved, tc.saved) || len(f.asked) != tc.homeroomDay {
				t.Fatalf("saved %v and asked for %d homeroom days, want %v and %d", f.saved, len(f.asked), tc.saved, tc.homeroomDay)
			}
		})
	}
}
