package domain

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrMessagesOff = errors.New("communication: messages are not switched on for this unit")
	// ErrNoTeacher means that nobody leads the child's class today, or that the child is in none.
	ErrNoTeacher = errors.New("communication: the child has no homeroom teacher")
	// ErrNoConversation says no more than that: the reason can concern the other parent.
	ErrNoConversation = errors.New("communication: the caller has no conversation about this child")
	ErrNoOpening      = errors.New("communication: no service hours in the coming year")
)

// Who wrote a message.
const (
	ByGuardian = "guardian"
	ByTeacher  = "teacher"
)

const longestMessage = 2000

// Conversation is one guardian and one homeroom teacher about one child, while the child is in the teacher's class.
type Conversation struct{ Student, Guardian, Teacher, Class value.ID }

// Token binds a draft to the people and class in the inbox without publishing their identifiers.
func (c Conversation) Token() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(c.Student.String()+c.Guardian.String()+c.Teacher.String()+c.Class.String())))
}

// Submission keeps the request as sent, before its text is cleaned for display.
type Submission struct {
	Key, Text, Conversation string
}

type Message struct {
	ID     value.ID
	Author string
	Body   string
	SentAt time.Time
	// ReachesAt is when the other side sees it.
	ReachesAt time.Time
}

// Hours are the service hours of a school. Open and Close are minutes after midnight in Zone.
type Hours struct {
	Days        []int32 // ISO weekdays, Monday is 1
	Open, Close int
	Closed      []value.Date
	Zone        *time.Location
}

const minutesPerHour = 60

// Next returns at when the school is open then, and otherwise the next opening. It looks one year ahead.
func (h Hours) Next(at time.Time) (time.Time, error) {
	if h.Open >= h.Close {
		return time.Time{}, ErrNoOpening
	}
	local := at.In(h.Zone)
	year, month, day := local.Date()
	for ahead := range 366 {
		opens := time.Date(year, month, day+ahead, h.Open/minutesPerHour, h.Open%minutesPerHour, 0, 0, h.Zone)
		closes := time.Date(year, month, day+ahead, h.Close/minutesPerHour, h.Close%minutesPerHour, 0, 0, h.Zone)
		if !h.serves(opens) || !local.Before(closes) {
			continue
		}
		if local.Before(opens) {
			return opens, nil
		}
		return at, nil
	}
	return time.Time{}, ErrNoOpening
}

func (h Hours) serves(day time.Time) bool {
	weekday := int32(day.Weekday()) //nolint:gosec // 0 to 6
	if weekday == 0 {
		weekday = 7
	}
	onDay := func(d value.Date) bool { return d.String() == day.Format(time.DateOnly) }
	return slices.Contains(h.Days, weekday) && !slices.ContainsFunc(h.Closed, onDay)
}

// CleanMessage trims a text and checks its length.
func CleanMessage(body string) (string, error) {
	body = cleanText(body)
	if body == "" || utf8.RuneCountInString(body) > longestMessage {
		return "", &FieldError{"body.body", "Pesan berisi 1 sampai 2.000 karakter"}
	}
	return body, nil
}

// cleanText keeps line breaks, makes a tab a space and loses everything else that is invisible.
func cleanText(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)):
			return -1
		}
		return r
	}, s))
}

func oneLine(s string) string { return strings.Join(strings.Fields(cleanText(s)), " ") }
