package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// ChildSchool is what a guardian's side of a conversation asks about the school of the request's child.
type ChildSchool interface {
	// Teacher returns who leads the child's class today and the conversation with them. It returns ErrMessagesOff while
	// the unit has no messages and ErrNoTeacher when nobody leads the class.
	Teacher(ctx context.Context) (Person, d.Conversation, error)
	Hours(ctx context.Context) (d.Hours, error)
}

// GuardianMessages is the guardian's side (0037).
type GuardianMessages struct {
	School ChildSchool
	Store  MessageStore
	Clock  value.Clock
}

// Inbox is the conversation as its guardian sees it.
type Inbox struct {
	Conversation string
	Teacher      string // empty while nobody leads the class
	New          bool
	Hours        d.Hours
	Messages     []d.Message
	Next         *Position
}

func (s *GuardianMessages) Read(ctx context.Context, after *Position, limit int) (Inbox, error) {
	teacher, c, err := s.School.Teacher(ctx)
	if errors.Is(err, d.ErrNoTeacher) {
		return Inbox{}, nil
	}
	if err != nil {
		return Inbox{}, err
	}
	out := Inbox{Teacher: teacher.Name, Conversation: c.Token()}
	if out.Hours, err = s.School.Hours(ctx); err != nil {
		return Inbox{}, err
	}
	rows, unread, err := s.Store.Messages(ctx, c, d.ByGuardian, s.Clock.Now(), after, limit+1)
	out.New = unread
	out.Messages, out.Next = messagePage(rows, limit)
	return out, err
}

// Send accepts a message at any hour. It reaches the teacher when the school is open.
func (s *GuardianMessages) Send(ctx context.Context, request d.Submission) (d.Message, bool, error) {
	body, err := d.CleanMessage(request.Text)
	if err != nil {
		return d.Message{}, false, err
	}
	_, c, err := s.School.Teacher(ctx)
	if err != nil {
		return d.Message{}, false, err
	}
	hours, err := s.School.Hours(ctx)
	if err != nil {
		return d.Message{}, false, err
	}
	now := s.Clock.Now()
	reaches, err := hours.Next(now)
	if err != nil {
		return d.Message{}, false, err
	}
	return s.Store.Send(ctx, c, d.Message{ID: value.NewID(), Author: d.ByGuardian, Body: body, SentAt: now, ReachesAt: reaches}, request)
}

// Seen marks what the guardian was shown: until is when the newest of it reached them.
func (s *GuardianMessages) Seen(ctx context.Context, until time.Time) error {
	_, c, err := s.School.Teacher(ctx)
	if errors.Is(err, d.ErrNoTeacher) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.Store.Seen(ctx, c, d.ByGuardian, until, s.Clock.Now())
}
