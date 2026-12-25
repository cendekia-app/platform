package application

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

// QuestionPage is one page of the bank. Me tells which questions the caller may change.
type QuestionPage struct {
	Me    Person
	Items []d.Question
	More  bool
}

// Questions lists what the caller may read, newest first.
func (s *Service) Questions(ctx context.Context, f QuestionFilter) (QuestionPage, error) {
	me, subjects, err := s.reader(ctx, ReadQuestions)
	if err != nil {
		return QuestionPage{}, err
	}
	out := QuestionPage{Me: me}
	limit := f.Limit
	f.Reader, f.Subjects, f.Limit = me, subjects, limit+1
	err = s.Store.Within(ctx, false, func(tx Session) (e error) {
		out.Items, e = tx.Questions(ctx, f)
		return e
	})
	if len(out.Items) > limit {
		out.Items, out.More = out.Items[:limit], true
	}
	return out, err
}

// AddQuestions saves a batch as a whole. A repeated key returns what the first request saved.
func (s *Service) AddQuestions(ctx context.Context, key string, rows []d.Question) (QuestionPage, bool, error) {
	me, subjects, err := s.writer(ctx, ReadQuestions)
	if err != nil {
		return QuestionPage{}, false, err
	}
	for i, q := range rows {
		if !slices.Contains(subjects, q.Subject) {
			return QuestionPage{}, false, d.ErrSubject
		}
		q, err := q.Clean()
		if err != nil {
			return QuestionPage{}, false, at(err, fmt.Sprintf("body.items[%d].", i))
		}
		q.ID, q.Author, q.CreatedAt, q.Version = value.NewID(), me.Staff, me.At, 1
		rows[i] = q
	}
	out, replay := QuestionPage{Me: me, Items: rows}, false
	err = s.Store.Within(ctx, true, func(tx Session) error {
		for i, q := range rows {
			if err := checkFiles(ctx, tx, q.Content); err != nil {
				return at(err, fmt.Sprintf("body.items[%d].", i))
			}
		}
		added, err := tx.AddQuestions(ctx, rows, key)
		if err != nil {
			return err
		}
		if !added {
			replay = true
			out.Items, err = tx.QuestionsByKey(ctx, me.Staff, key)
			if err == nil && !same(out.Items, rows) {
				return d.ErrKeyReused
			}
			return err
		}
		return tx.Record(ctx, Change{Action: "exam.question.create", Target: "exam.question", ID: rows[0].ID, Fields: map[string]any{"questions": len(rows)}})
	})
	return out, replay, err
}

func at(err error, prefix string) error {
	if f, ok := err.(*d.FieldError); ok { //nolint:errorlint // Clean returns it unwrapped.
		return &d.FieldError{Field: prefix + f.Field, Message: f.Message}
	}
	return err
}

// same compares a retry with what was saved, as far as nobody changed it since.
func same(saved, sent []d.Question) bool {
	return len(saved) == len(sent) && !slices.ContainsFunc(saved, func(q d.Question) bool {
		i := slices.IndexFunc(sent, func(x d.Question) bool {
			return x.Subject == q.Subject && x.Kind == q.Kind && reflect.DeepEqual(x.Content, q.Content)
		})
		return i < 0 && q.Version == 1
	})
}

// SaveQuestion changes the caller's own question. Papers that are final keep their copy.
func (s *Service) SaveQuestion(ctx context.Context, version int32, q d.Question) (Person, d.Question, error) {
	me, subjects, err := s.writer(ctx, ReadQuestions)
	if err != nil {
		return me, q, err
	}
	if q, err = q.Clean(); err != nil {
		return me, q, at(err, "body.")
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		found, err := tx.Questions(ctx, QuestionFilter{Reader: me, IDs: []value.ID{q.ID}, Mine: true, WithArchived: true, Limit: 1})
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return d.ErrNotFound
		}
		old := found[0]
		if old.Version != version {
			return &d.VersionError{Current: old.Version}
		}
		if q.Subject != old.Subject && !slices.Contains(subjects, q.Subject) {
			return d.ErrSubject
		}
		if err := checkFiles(ctx, tx, q.Content); err != nil {
			return at(err, "body.")
		}
		q.Author, q.CreatedAt, q.Version = old.Author, old.CreatedAt, old.Version+1
		if err := tx.SaveQuestion(ctx, q); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "exam.question.update", Target: "exam.question", ID: q.ID, Fields: map[string]any{"shared": q.Shared, "archived": q.Archived}})
	})
	return me, q, err
}
