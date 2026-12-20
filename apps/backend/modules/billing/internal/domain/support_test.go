package domain

import (
	"errors"
	"testing"
	"time"
)

func TestTicketTransitions(t *testing.T) {
	t.Parallel()
	then := time.Date(2027, 1, 4, 2, 0, 0, 0, time.UTC)
	now := then.Add(40 * time.Minute)
	r := SupportTicket{CreateSupportTicketRequest: CreateSupportTicketRequest{ReceivedAt: then, Summary: "Import blocked"}, Status: "open", Version: 1}
	for _, tc := range []struct {
		cmd  TicketChange
		want string
		err  error
	}{
		{TicketChange{Action: "reopen"}, "open", ErrTicketOpen},
		{TicketChange{Action: "respond", At: then.Add(-time.Minute)}, "open", ErrTicketTime},
		{TicketChange{Action: "respond", At: now}, "responded", nil},
		{TicketChange{Action: "respond", At: now}, "responded", ErrAlreadyResponded},
		{TicketChange{Action: "resolve", Resolution: "Fixed import"}, "resolved", nil},
		{TicketChange{Action: "update"}, "resolved", ErrTicketResolved},
		{TicketChange{Action: "reopen"}, "open", nil},
		{TicketChange{Action: "resolve", Resolution: "Fixed again"}, "resolved", nil},
	} {
		v := r.Version
		err := r.Apply(tc.cmd, now)
		if !errors.Is(err, tc.err) || r.Status != tc.want || (err != nil && v != r.Version) {
			t.Fatalf("%s: %s %v", tc.cmd.Action, r.Status, err)
		}
		if r.Status == "open" && (r.RespondedAt != nil || r.FirstResponseWorkingMinutes != nil) {
			t.Fatal("stale response")
		}
		if r.Status != "open" && (r.FirstResponseWorkingMinutes == nil || *r.FirstResponseWorkingMinutes != 40) {
			t.Fatal("wrong response time")
		}
	}
}
func TestSupportPersonalData(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"Call 081234567890", "Call +62 812-3456-7890", "id 1234567890", "id 1234567890123456", "test@example.invalid"} {
		if !errors.Is(CheckSupportText(s), ErrPersonalData) {
			t.Error("accepted personal data")
		}
	}
}
