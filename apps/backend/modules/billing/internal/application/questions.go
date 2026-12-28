package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// Permissions for the questions a person of a school sends to Cendekia (spec 0030).
const (
	ReadQuestions = "billing.support_question.read"
	AskQuestions  = "billing.support_question.create"
)

// QuestionStore keeps the questions of the person in ctx, in the unit they work in. It reaches nobody else's.
type QuestionStore interface {
	// Mine lists the newest questions without their messages.
	Mine(ctx context.Context) ([]domain.Question, error)
	Get(ctx context.Context, id value.ID) (domain.Question, error)
	// Ask saves a question with its first message. The key makes a retry return the first result.
	Ask(ctx context.Context, q domain.Question, key string) (id value.ID, again bool, err error)
	// Add saves one more message, which opens a solved question again.
	Add(ctx context.Context, id value.ID, m domain.SupportMessage, key string) (again bool, err error)
}

// Questions lets staff of a school ask Cendekia something and read the answer.
type Questions struct {
	Store QuestionStore
	Clock value.Clock
	Open  func(context.Context) (bool, error)
}

func (s *Questions) Mine(ctx context.Context) ([]domain.Question, error) { return s.Store.Mine(ctx) }

func (s *Questions) Get(ctx context.Context, id value.ID) (domain.Question, error) {
	return s.Store.Get(ctx, id)
}

// Ask sends a new question (FR-010).
func (s *Questions) Ask(ctx context.Context, subject, text, page, key string) (domain.Question, bool, error) {
	if err := domain.CheckSupportText(subject); err != nil {
		return domain.Question{}, false, err
	}
	m, err := s.message(ctx, text, 10)
	if err != nil {
		return domain.Question{}, false, err
	}
	id, again, err := s.Store.Ask(ctx, domain.Question{ID: value.NewID(), Subject: subject, Page: page, AskedAt: m.SentAt, Messages: []domain.SupportMessage{m}}, key)
	return s.saved(ctx, id, again, err)
}

// Add sends one more message (FR-012).
func (s *Questions) Add(ctx context.Context, id value.ID, text, key string) (domain.Question, bool, error) {
	m, err := s.message(ctx, text, 1)
	if err != nil {
		return domain.Question{}, false, err
	}
	again, err := s.Store.Add(ctx, id, m, key)
	return s.saved(ctx, id, again, err)
}

func (s *Questions) saved(ctx context.Context, id value.ID, again bool, err error) (domain.Question, bool, error) {
	if err != nil {
		return domain.Question{}, false, err
	}
	q, err := s.Store.Get(ctx, id)
	return q, again, err
}

func (s *Questions) message(ctx context.Context, text string, atLeast int) (domain.SupportMessage, error) {
	on, err := s.Open(ctx)
	if err != nil {
		return domain.SupportMessage{}, err
	}
	if !on {
		return domain.SupportMessage{}, domain.ErrQuestionsOff
	}
	if err := domain.CheckMessage(text, atLeast); err != nil {
		return domain.SupportMessage{}, err
	}
	return domain.SupportMessage{ID: value.NewID(), FromSchool: true, Text: text, SentAt: s.Clock.Now()}, nil
}
