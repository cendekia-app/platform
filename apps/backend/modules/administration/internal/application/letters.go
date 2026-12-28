package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
)

const letterTarget = "administration.letter"

// LetterPage is part of the register of outgoing letters.
type LetterPage struct {
	Items  []d.Letter
	Pupils map[value.ID]d.Pupil
	More   bool
}

// Letters lists outgoing letters, newest first.
func (s *Service) Letters(ctx context.Context, f LetterFilter) (LetterPage, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return LetterPage{}, err
	}
	limit := f.Limit
	f.Limit++
	var out LetterPage
	if err := s.Store.Letters(ctx, false, func(tx Letters) (e error) {
		out.Items, e = tx.Letters(ctx, f)
		return e
	}); err != nil {
		return out, err
	}
	out.Items, out.More = firstOf(out.Items, limit)
	var about []value.ID
	for _, l := range out.Items {
		if l.Student != nil {
			about = append(about, *l.Student)
		}
	}
	out.Pupils, err = s.School.Pupils(ctx, about, me.Today)
	return out, err
}

// complete shows a letter as it prints. Until it is issued, the letterhead and the pupil are those of today.
func (s *Service) complete(ctx context.Context, me Person, l d.Letter) (d.Letter, error) {
	if l.Head == nil {
		head, about, err := s.facts(ctx, me, l)
		if err != nil {
			return l, err
		}
		l.Head, l.About = &head, about
	}
	if l.Student == nil {
		return l, nil
	}
	return l, s.School.Seen(ctx, "getLetter", []value.ID{*l.Student})
}

func (s *Service) facts(ctx context.Context, me Person, l d.Letter) (d.Head, *d.Pupil, error) {
	head, err := s.School.Head(ctx, me.Today)
	if err != nil || l.Student == nil {
		return head, nil, err
	}
	found, err := s.School.Pupils(ctx, []value.ID{*l.Student}, me.Today)
	about := found[*l.Student]
	return head, &about, err
}

// Letter reads one letter.
func (s *Service) Letter(ctx context.Context, id value.ID) (d.Letter, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return d.Letter{}, err
	}
	l, err := s.letter(ctx, id)
	if err != nil {
		return l, err
	}
	return s.complete(ctx, me, l)
}

func (s *Service) letter(ctx context.Context, id value.ID) (l d.Letter, err error) {
	err = s.Store.Letters(ctx, false, func(tx Letters) (e error) {
		l, e = tx.Letter(ctx, id, false)
		return e
	})
	return l, err
}

func (s *Service) checked(ctx context.Context, t d.LetterText) (Person, d.LetterText, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return me, t, err
	}
	if t, err = t.Clean(); err != nil || t.Student == nil {
		return me, t, err
	}
	_, err = s.School.Pupils(ctx, []value.ID{*t.Student}, me.Today)
	return me, t, err
}

// AddLetter keeps a draft.
func (s *Service) AddLetter(ctx context.Context, key string, form d.LetterText) (d.Letter, bool, error) {
	me, t, err := s.checked(ctx, form)
	if err != nil {
		return d.Letter{}, false, err
	}
	l := d.Letter{ID: value.NewID(), LetterText: t, State: d.Draft, Version: 1}
	head, about, err := s.facts(ctx, me, l)
	if err != nil {
		return d.Letter{}, false, err
	}
	req := Creation{By: me.Account, Target: letterTarget, Key: key}
	var replay bool
	err = s.Store.Letters(ctx, true, func(tx Letters) error {
		var e error
		replay, e = tx.CreateOnce(ctx, req, form, &l, func() error {
			l.Head, l.About = &head, about
			if err := tx.AddLetter(ctx, l, me.Account); err != nil {
				return err
			}
			return tx.Record(ctx, Change{Action: "administration.letter.create", Target: letterTarget, ID: l.ID, Fields: map[string]any{"kind": t.Kind}})
		})
		return e
	})
	if err != nil {
		return l, false, err
	}
	l, err = s.complete(ctx, me, l)
	return l, replay, err
}

// changeLetter runs one step of a letter at the version the caller read, and records it.
func (s *Service) changeLetter(ctx context.Context, me Person, id value.ID, version int32, action string, step func(Letters, *d.Letter) error) (d.Letter, error) {
	var l d.Letter
	err := s.Store.Letters(ctx, true, func(tx Letters) (err error) {
		if l, err = tx.Letter(ctx, id, true); err != nil {
			return err
		}
		if err := atVersion(l.Version, version); err != nil {
			return err
		}
		if err := step(tx, &l); err != nil {
			return err
		}
		if err := tx.SaveLetter(ctx, l); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "administration.letter." + action, Target: letterTarget, ID: id, Fields: map[string]any{"status": string(l.State)}})
	})
	if err != nil {
		return l, err
	}
	return s.complete(ctx, me, l)
}

// SaveLetter changes a draft.
func (s *Service) SaveLetter(ctx context.Context, id value.ID, version int32, t d.LetterText) (d.Letter, error) {
	me, t, err := s.checked(ctx, t)
	if err != nil {
		return d.Letter{}, err
	}
	return s.changeLetter(ctx, me, id, version, "update", func(_ Letters, l *d.Letter) error { return l.Edit(t) })
}

func (s *Service) stepLetter(ctx context.Context, id value.ID, version int32, action string, step func(*d.Letter) error) (d.Letter, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return d.Letter{}, err
	}
	return s.changeLetter(ctx, me, id, version, action, func(_ Letters, l *d.Letter) error { return step(l) })
}

// SubmitLetter asks the principal to sign.
func (s *Service) SubmitLetter(ctx context.Context, id value.ID, version int32) (d.Letter, error) {
	return s.stepLetter(ctx, id, version, "submit", (*d.Letter).Submit)
}

// ReturnLetter sends a letter back to the office.
func (s *Service) ReturnLetter(ctx context.Context, id value.ID, version int32, reason string) (d.Letter, error) {
	return s.stepLetter(ctx, id, version, "return", func(l *d.Letter) error { return l.Return(reason) })
}

// VoidLetter cancels an issued letter.
func (s *Service) VoidLetter(ctx context.Context, id value.ID, version int32, reason string) (d.Letter, error) {
	return s.stepLetter(ctx, id, version, "void", func(l *d.Letter) error { return l.Cancel(reason) })
}

// IssueLetter numbers a letter and keeps it as it leaves the school.
func (s *Service) IssueLetter(ctx context.Context, id value.ID, version int32) (d.Letter, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return d.Letter{}, err
	}
	l, err := s.letter(ctx, id)
	if err != nil {
		return l, err
	}
	head, about, err := s.facts(ctx, me, l)
	if err != nil {
		return l, err
	}
	return s.changeLetter(ctx, me, id, version, "issue", func(tx Letters, l *d.Letter) error {
		if err := l.Issue(head, about, me.Today); err != nil {
			return err
		}
		l.Number, err = tx.Number(ctx, LetterSeries, me.Today)
		return err
	})
}

// DiscardLetter removes a draft. It never had a number.
func (s *Service) DiscardLetter(ctx context.Context, id value.ID, version int32) error {
	if _, err := s.School.Caller(ctx); err != nil {
		return err
	}
	return s.Store.Letters(ctx, true, func(tx Letters) error {
		l, err := tx.Letter(ctx, id, true)
		if err != nil {
			return err
		}
		if err := atVersion(l.Version, version); err != nil {
			return err
		}
		if l.State != d.Draft {
			return d.ErrState
		}
		if err := tx.RemoveLetter(ctx, id); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "administration.letter.discard", Target: letterTarget, ID: id})
	})
}
