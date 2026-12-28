package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ChannelApp marks a ticket that somebody of a school sent from the app (spec 0030).
const ChannelApp = "app"

var (
	ErrQuestionsOff     = errors.New("questions are off")
	ErrTooManyQuestions = errors.New("too many unsolved questions")
	ErrTooManyMessages  = errors.New("too many messages")
	ErrNotFromApp       = errors.New("ticket is not from the app")
	ErrAnswerInApp      = errors.New("ticket is answered in the app")
)

// SupportMessage is one text in a question, of the person who asks or of Cendekia.
type SupportMessage struct {
	ID         value.ID
	FromSchool bool
	Text       string
	SentAt     time.Time
}

// Question is a ticket from the app as the person who asks sees it.
type Question struct {
	ID      value.ID
	Subject string
	Page    string
	Status  string
	AskedAt time.Time
	// Messages are in the order they were sent.
	Messages []SupportMessage
}

// CheckMessage refuses a text that is too short, too long, or that tells how to reach or identify a person (FR-015).
func CheckMessage(text string, atLeast int) error {
	if value.HasContactOrID(text) {
		return ErrPersonalData
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(text)); n < atLeast || n > 2000 {
		return ErrTicketInvalid
	}
	return nil
}

// MaySend refuses a person's next message when they sent 30 in the last hour, or when a new question would be their
// sixth unsolved one (BR-001).
func MaySend(lastHour, unsolved int, asks bool) error {
	if lastHour >= 30 {
		return ErrTooManyMessages
	}
	if asks && unsolved >= 5 {
		return ErrTooManyQuestions
	}
	return nil
}

// Answer moves a question from the app on after a message of Cendekia. The first one is the first response, measured from
// since: when the school started to wait.
func (r *SupportTicket) Answer(since, now time.Time) error {
	switch {
	case r.Channel != ChannelApp:
		return ErrNotFromApp
	case r.Status == "resolved":
		return ErrTicketResolved
	case r.RespondedAt == nil:
		if err := r.respond(since, now); err != nil {
			return err
		}
	}
	r.Status = "responded"
	r.Version++
	return nil
}
