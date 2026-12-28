package application_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"pgregory.net/rapid"

	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

func TestArrivalCutoff(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		minute := rapid.IntRange(0, 1439).Draw(t, "minute")
		cutoff := rapid.IntRange(0, 1439).Draw(t, "cutoff")
		zone := time.FixedZone("school", rapid.IntRange(7, 9).Draw(t, "offset")*3600)
		at := time.Date(2026, 12, 26, minute/60, minute%60, 59, 0, zone).UTC()
		age := time.Duration(rapid.IntRange(-1, 86401).Draw(t, "age")) * time.Second
		a, err := d.ArrivalAt(at, at.Add(age), zone, fmt.Sprintf("%02d:%02d", cutoff/60, cutoff%60))
		if age < 0 || age > 24*time.Hour {
			if !errors.Is(err, d.ErrUnreadable) {
				t.Fatal("outside queue window")
			}
			return
		}
		if err != nil || a.Late != (minute > cutoff) || a.Day.String() != "2026-12-26" {
			t.Fatalf("local arrival %+v: %v", a, err)
		}
	})
}
