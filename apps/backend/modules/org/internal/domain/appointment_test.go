package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestFutureAppointmentChange(t *testing.T) {
	today, _ := value.ParseDate("2027-01-10")
	start, _ := value.ParseDate("2027-01-12")
	a := Appointment{Start: start, Version: 1}
	for _, day := range []string{"2027-01-09", "2027-01-10", "2027-01-11"} {
		next, _ := value.ParseDate(day)
		changed, err := a.Change(AppointmentChange{Start: &next, Version: 1}, today)
		if next.After(today) {
			if err != nil || changed.Start != next {
				t.Fatal(day, err)
			}
		} else if !errors.Is(err, ErrInEffect) || changed.Start != start {
			t.Fatal(day, err)
		}
	}
	evidence := value.NewID()
	a.Number = "123"
	a.Evidence = &evidence
	if f := a.Fields(); f["identifier"] != "123" || f["identifierEvidenceRef"] != evidence.String() {
		t.Fatal("missing audit fields")
	}
}
