package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestGateCollector(t *testing.T) {
	now := time.Date(2026, 11, 14, 8, 0, 0, 0, time.UTC)
	by := Moment{Day: value.DateFromUTC(now), Now: now, Staff: value.NewID()}
	permit := GateLeave{StudentID: value.NewID(), GuardianID: value.NewID(), Name: "Santi", Authorised: true}
	line, err := by.Permit(permit, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name                string
		checked, self, late bool
		want                error
	}{
		{"Rini", true, false, false, ErrCheck}, {"Santi", false, false, false, ErrCheck}, {"Santi", true, true, false, ErrCheck}, {"Santi", true, false, true, ErrClosed}, {"santi", true, false, false, nil},
	} {
		guard := by
		if !tc.self {
			guard.Staff = value.NewID()
		}
		if tc.late {
			guard.Day = by.Day.AddDays(1)
		}
		out, err := line.Collect(guard, GateCheck{Name: tc.name, Checked: tc.checked})
		if !errors.Is(err, tc.want) || err == nil && (out.Name != nil || out.Entry.Closed == nil) {
			t.Fatalf("check: %v", err)
		}
	}
	if _, err := by.Admit(GateVisit{Name: "123456", Expected: true}); !errors.Is(err, ErrInvalid) {
		t.Fatal("ID number accepted")
	}
}
