package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestCheckMessage(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]error{
		"Setoran kelas 4A tidak bisa dikirim":          nil,
		"  pendek  ":                                   ErrTicketInvalid,
		strings.Repeat("a", 2001):                      ErrTicketInvalid,
		"Telepon saya di 0812-3456-7890 ya":            ErrPersonalData,
		"NISN murid itu 0098765432, tolong dicek":      ErrPersonalData,
		"Kirim ke nama@example.invalid saja, terima k": ErrPersonalData,
	} {
		if err := CheckMessage(text, 10); !errors.Is(err, want) {
			t.Errorf("%.40q: %v, want %v", text, err, want)
		}
	}
	if err := CheckMessage("Oke", 1); err != nil {
		t.Errorf("a short follow-up: %v", err)
	}
}

func TestMaySend(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		lastHour, unsolved int
		asks               bool
		want               error
	}{
		{0, 0, true, nil}, {29, 4, true, nil}, {30, 0, false, ErrTooManyMessages}, {0, 5, true, ErrTooManyQuestions}, {0, 5, false, nil},
	} {
		if err := MaySend(c.lastHour, c.unsolved, c.asks); !errors.Is(err, c.want) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

// Monday 4 January 2027, 09:00 WIB: the first answer after 40 minutes is measured, the second is not, and a question that
// was solved and asked again is measured from the new message.
func TestAnswersOfAQuestion(t *testing.T) {
	t.Parallel()
	asked := time.Date(2027, 1, 4, 2, 0, 0, 0, time.UTC)
	unit := value.NewID()
	r := SupportTicket{TicketContact: TicketContact{UnitID: &unit, ReceivedAt: asked}, Channel: ChannelApp, Status: "open", Version: 1}
	must := func(err error, status string, minutes int32) {
		t.Helper()
		if err != nil || r.Status != status || r.FirstResponseWorkingMinutes == nil || *r.FirstResponseWorkingMinutes != minutes {
			t.Fatalf("%v %s %v", err, r.Status, r.FirstResponseWorkingMinutes)
		}
	}
	must(r.Answer(asked, asked.Add(40*time.Minute)), "responded", 40)
	r.Status = "open" // the person wrote again
	must(r.Answer(asked.Add(time.Hour), asked.Add(2*time.Hour)), "responded", 40)
	must(r.Apply(TicketChange{Action: "resolve", Resolution: "Sudah diperbaiki"}, asked.Add(3*time.Hour)), "resolved", 40)
	if err := r.Answer(asked, asked.Add(4*time.Hour)); !errors.Is(err, ErrTicketResolved) {
		t.Errorf("answer to a solved question: %v", err)
	}
	r.Status, r.RespondedAt, r.ResolvedAt, r.FirstResponseWorkingMinutes = "open", nil, nil, nil // asked again
	again := asked.Add(24 * time.Hour)                                                           // Tuesday is a holiday
	must(r.Apply(TicketChange{Action: "resolve", Resolution: "Sudah diperbaiki", Since: again}, again.Add(24*time.Hour+30*time.Minute)), "resolved", 90)

	other := SupportTicket{TicketContact: TicketContact{UnitID: &unit, ReceivedAt: asked}, Channel: "phone", Status: "open"}
	if err := other.Answer(asked, asked); !errors.Is(err, ErrNotFromApp) {
		t.Errorf("answer to a phone call: %v", err)
	}
	r.Status = "open"
	if err := r.Apply(TicketChange{Action: "respond", At: again}, again); !errors.Is(err, ErrAnswerInApp) {
		t.Errorf("response without an answer: %v", err)
	}
	if err := r.Apply(TicketChange{Action: "update", Patch: UpdateSupportTicketRequest{UnitID: &unit}}, again); !errors.Is(err, ErrTicketInvalid) {
		t.Errorf("moved to another unit: %v", err)
	}
}
