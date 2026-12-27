package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// Staffroom is what a teacher's side of a conversation asks of the modules that own classes, people and access.
type Staffroom interface {
	// Teacher returns the caller and the classes they lead today. It returns ErrMessagesOff while the unit has no messages.
	Teacher(ctx context.Context) (by Caller, classes []value.ID, err error)
	// ClassOf returns the class of child today, zero while there is none.
	ClassOf(ctx context.Context, child value.ID) (value.ID, error)
	// Guardians lists the guardians who can use the portal for child now.
	Guardians(ctx context.Context, child value.ID) ([]Person, error)
	// Name fills in who a list of conversations is about, and leaves out one whose child left
	// the class or whose guardian no longer sees the child.
	Name(ctx context.Context, threads []Thread) ([]NamedThread, error)
}

// NamedThread is a conversation as the teacher's list shows it.
type NamedThread struct {
	Thread
	StudentName, GuardianName, ClassName string
}

// TeacherMessages is the homeroom teacher's side (0037).
type TeacherMessages struct {
	School Staffroom
	Store  MessageStore
}

// Threads lists the teacher's conversations, newest first.
func (s *TeacherMessages) Threads(ctx context.Context) ([]NamedThread, error) {
	by, classes, err := s.School.Teacher(ctx)
	if err != nil || len(classes) == 0 {
		return nil, err
	}
	threads, err := s.Store.Threads(ctx, *by.Staff, classes, by.At)
	if err != nil || len(threads) == 0 {
		return nil, err
	}
	return s.School.Name(ctx, threads)
}

// Contacts lists the guardians of a child whom the teacher may write to.
func (s *TeacherMessages) Contacts(ctx context.Context, child value.ID) ([]Person, error) {
	if _, _, err := s.class(ctx, child); err != nil {
		return nil, err
	}
	return s.School.Guardians(ctx, child)
}

// class returns the caller and the class of child, if the caller leads it today.
func (s *TeacherMessages) class(ctx context.Context, child value.ID) (Caller, value.ID, error) {
	by, classes, err := s.School.Teacher(ctx)
	if err != nil {
		return by, value.ID{}, err
	}
	class, err := s.School.ClassOf(ctx, child)
	if err != nil {
		return by, class, err
	}
	if !(d.Reach{Classes: classes}).Covers(d.Class, &class) {
		return by, class, d.ErrNoConversation
	}
	return by, class, nil
}

// with checks on every request that the teacher still leads the child's class and the guardian still sees the child.
func (s *TeacherMessages) with(ctx context.Context, child, guardian value.ID) (Caller, d.Conversation, error) {
	by, class, err := s.class(ctx, child)
	if err != nil {
		return by, d.Conversation{}, err
	}
	guardians, err := s.School.Guardians(ctx, child)
	if err != nil {
		return by, d.Conversation{}, err
	}
	for _, g := range guardians {
		if g.ID == guardian {
			return by, d.Conversation{Student: child, Guardian: guardian, Teacher: *by.Staff, Class: class}, nil
		}
	}
	return by, d.Conversation{}, d.ErrNoConversation
}

func (s *TeacherMessages) List(ctx context.Context, child, guardian value.ID, after *Position, limit int) ([]d.Message, *Position, error) {
	by, c, err := s.with(ctx, child, guardian)
	if err != nil {
		return nil, nil, err
	}
	rows, _, err := s.Store.Messages(ctx, c, d.ByTeacher, by.At, after, limit+1)
	rows, next := messagePage(rows, limit)
	return rows, next, err
}

// Send reaches the guardian at once: a teacher decides when to write.
func (s *TeacherMessages) Send(ctx context.Context, child, guardian value.ID, body, key string) (d.Message, bool, error) {
	request := d.Submission{Key: key, Text: body}
	body, err := d.CleanMessage(body)
	if err != nil {
		return d.Message{}, false, err
	}
	by, c, err := s.with(ctx, child, guardian)
	if err != nil {
		return d.Message{}, false, err
	}
	return s.Store.Send(ctx, c, d.Message{ID: value.NewID(), Author: d.ByTeacher, Body: body, SentAt: by.At, ReachesAt: by.At}, request)
}

func (s *TeacherMessages) Seen(ctx context.Context, child, guardian value.ID, until time.Time) error {
	by, c, err := s.with(ctx, child, guardian)
	if err != nil {
		return err
	}
	return s.Store.Seen(ctx, c, d.ByTeacher, until, by.At)
}
