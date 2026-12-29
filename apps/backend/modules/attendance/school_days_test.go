package attendance

import (
	"context"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

func day(t *testing.T, iso string) value.Date {
	t.Helper()
	d, err := value.ParseDate(iso)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// changing is a school whose calendar is confirmed on one day and loses its Wednesdays on another.
type changing struct {
	setting.Service
	confirmed, noWednesday value.Date
}

func (c changing) Policy(_ context.Context, key string, on value.Date, out any) error {
	switch v := out.(type) {
	case *bool:
		*v = !on.Before(c.confirmed)
	case *[]int32:
		*v = []int32{1, 2, 3, 4, 5}
		if !on.Before(c.noWednesday) {
			*v = []int32{1, 2, 4, 5}
		}
	case *[]value.Date, *int32:
	default:
		panic(key)
	}
	return nil
}

func (c changing) Policies(ctx context.Context, on value.Date, out map[string]any) error {
	for key, dst := range out {
		if err := c.Policy(ctx, key, on, dst); err != nil {
			return err
		}
	}
	return nil
}

// Monday 8 to Sunday 14 February 2027.
func TestSchoolDaysFollowTheCalendarOfEachDay(t *testing.T) {
	t.Parallel()
	monday, wednesday, sunday := day(t, "2027-02-08"), day(t, "2027-02-10"), day(t, "2027-02-14")
	for name, c := range map[string]struct {
		settings    changing
		first, last value.Date
		days        int
		known       bool
	}{
		"a Wednesday before the change, alone":         {changing{confirmed: monday, noWednesday: day(t, "2027-02-11")}, wednesday, wednesday, 1, true},
		"the same Wednesday inside its week":           {changing{confirmed: monday, noWednesday: day(t, "2027-02-11")}, monday, sunday, 5, true},
		"a Wednesday after the change":                 {changing{confirmed: monday, noWednesday: monday}, monday, sunday, 4, true},
		"a calendar confirmed in the middle of a week": {changing{confirmed: wednesday, noWednesday: day(t, "2027-03-01")}, monday, sunday, 5, true},
		"no confirmed calendar":                        {changing{confirmed: day(t, "2027-03-01"), noWednesday: monday}, monday, sunday, 0, false},
	} {
		open, known, err := schoolDays{sources{Settings: c.settings}}.SchoolDays(t.Context(), c.first, c.last)
		if err != nil || known != c.known || len(open) != c.days {
			t.Errorf("%s: %v, known %v, %v", name, open, known, err)
		}
	}
}
