package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(t *testing.T, s string) value.Date {
	t.Helper()
	var d value.Date
	if err := d.UnmarshalText([]byte(s)); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestActivitiesRefuseWhatCannotBe(t *testing.T) {
	today, tomorrow := day(t, "2027-02-10"), day(t, "2027-02-11")
	_, err := Achievement{Title: " ", AchievedOn: today}.Clean(today)
	refusedField(t, err, "body.title")
	_, err = Achievement{Title: "Juara 1", AchievedOn: tomorrow}.Clean(today)
	refusedField(t, err, "body.achievedOn")
	_, err = Club{Name: "Pramuka", StartsAt: "15:00", EndsAt: "15:00"}.Clean()
	refusedField(t, err, "body.endsAt")
	_, err = Club{Name: " ", StartsAt: "15:00", EndsAt: "16:00"}.Clean()
	refusedField(t, err, "body.name")
	_, err = Note{Text: "x", HeldOn: tomorrow}.Clean(today)
	refusedField(t, err, "body.heldOn")
	_, err = Note{Text: "x", HeldOn: today, FollowUpOn: new(day(t, "2027-02-09"))}.Clean(today)
	refusedField(t, err, "body.followUpOn")
	_, err = Note{Text: "\n", HeldOn: today}.Clean(today)
	refusedField(t, err, "body.note")
	if n, err := (Note{Text: " x ", HeldOn: today, FollowUpOn: &tomorrow}).Clean(today); err != nil || n.Text != "x" {
		t.Errorf("note = %+v, %v", n, err)
	}
}
