package application

import (
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/security/internal/domain"
)

func TestGateDutyWindow(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		now := time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
		by := d.Moment{Day: value.DateFromUTC(now), Now: now, Staff: value.NewID()}
		start := rapid.Int32Range(0, 1439).Draw(t, "start")
		end := rapid.Int32Range(start+1, 1440).Draw(t, "end")
		shift := d.GateDuty{Day: by.Day, OfficerID: by.Staff, Start: start, End: end}
		r, err := by.Schedule(shift, nil)
		if err != nil {
			t.Fatal(err)
		}
		rows := []d.Line{r}
		other := shift
		other.Start = rapid.Int32Range(0, 1439).Draw(t, "second start")
		other.End = rapid.Int32Range(other.Start+1, 1440).Draw(t, "second end")
		_, err = by.Schedule(other, rows)
		if errors.Is(err, d.ErrBusy) != (other.Start < end && start < other.End) {
			t.Fatal("wrong overlap")
		}
		minute := rapid.Int32Range(0, 1439).Draw(t, "minute")
		by.Now = by.Now.Add(time.Duration(minute) * time.Minute)
		if by.Working(rows) != (minute >= start && minute < end) {
			t.Fatal("incorrect duty")
		}
	})
}
