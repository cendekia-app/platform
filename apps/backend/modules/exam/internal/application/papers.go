package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

// SittingLine is one class that takes or took a paper.
type SittingLine struct {
	Progress
	ClassName string
	Mine      bool
}

// PaperSheet is a paper with its questions and the classes the caller may see.
type PaperSheet struct {
	d.Paper
	Mine     bool
	Sittings []SittingLine
}

type PaperPage struct {
	Items []PaperSheet
	More  bool
}

// Papers lists what the caller may read, newest first and without questions.
func (s *Service) Papers(ctx context.Context, before value.ID, limit int) (PaperPage, error) {
	me, subjects, err := s.reader(ctx, ReadPapers)
	if err != nil {
		return PaperPage{}, err
	}
	var out PaperPage
	err = s.Store.Within(ctx, false, func(tx Session) error {
		rows, err := tx.Papers(ctx, PaperFilter{Reader: me, Subjects: subjects, Before: before, Limit: limit + 1})
		if err != nil {
			return err
		}
		if len(rows) > limit {
			rows, out.More = rows[:limit], true
		}
		ids := make([]value.ID, len(rows))
		for i, p := range rows {
			ids[i] = p.ID
			out.Items = append(out.Items, PaperSheet{Paper: p, Mine: p.Author == me.Staff})
		}
		return s.sittings(ctx, tx, me, ids, out.Items)
	})
	return out, err
}

// sittings puts the classes the caller may see under their papers.
func (s *Service) sittings(ctx context.Context, tx Session, me Person, papers []value.ID, sheets []PaperSheet) error {
	rows, err := tx.Sittings(ctx, papers)
	if err != nil || len(rows) == 0 {
		return err
	}
	own, terms := map[value.ID]bool{}, map[value.ID]Term{}
	if me.Staff != (value.ID{}) {
		mine, err := s.School.Teaching(ctx, TeachingFilter{Staff: me.Staff})
		if err != nil {
			return err
		}
		for _, t := range mine {
			own[t.ID] = true
		}
	}
	for _, r := range rows {
		if !me.All && !own[r.Teaching] {
			continue
		}
		if _, ok := terms[r.Semester]; !ok {
			if terms[r.Semester], err = s.School.Term(ctx, r.Semester); err != nil {
				return err
			}
		}
		i := slices.IndexFunc(sheets, func(p PaperSheet) bool { return p.ID == r.Paper })
		sheets[i].Sittings = append(sheets[i].Sittings, SittingLine{Progress: r, ClassName: terms[r.Semester].Classes[r.Class], Mine: own[r.Teaching]})
	}
	return nil
}

// AddPaper starts a draft without questions.
func (s *Service) AddPaper(ctx context.Context, key string, p d.Paper) (PaperSheet, bool, error) {
	me, subjects, err := s.writer(ctx, ReadPapers)
	if err != nil {
		return PaperSheet{}, false, err
	}
	if p, err = p.Clean(); err != nil {
		return PaperSheet{}, false, err
	}
	if !slices.Contains(subjects, p.Subject) {
		return PaperSheet{}, false, d.ErrSubject
	}
	p.ID, p.Author, p.CreatedAt, p.Status, p.Version = value.NewID(), me.Staff, me.At, d.Draft, 1
	replay := false
	err = s.Store.Within(ctx, true, func(tx Session) error {
		added, err := tx.AddPaper(ctx, p, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "exam.paper.create", Target: "exam.paper", ID: p.ID, Fields: map[string]any{"minutes": p.Minutes}})
		}
		replay = true
		sent := p
		if p, err = tx.PaperByKey(ctx, me.Staff, key); err != nil {
			return err
		}
		if p.Version == 1 && (p.Subject != sent.Subject || p.Title != sent.Title) {
			return d.ErrKeyReused
		}
		p.Items, err = tx.Items(ctx, p.ID)
		return err
	})
	return PaperSheet{Paper: p, Mine: true}, replay, err
}

// load reads a paper the caller may see, with its questions.
func load(ctx context.Context, tx Session, me Person, subjects []value.ID, id value.ID, lock bool) (d.Paper, error) {
	rows, err := tx.Papers(ctx, PaperFilter{Reader: me, Subjects: subjects, ID: id, Limit: 1, Lock: lock})
	if err != nil {
		return d.Paper{}, err
	}
	if len(rows) == 0 {
		return d.Paper{}, d.ErrNotFound
	}
	rows[0].Items, err = tx.Items(ctx, id)
	return rows[0], err
}

func (s *Service) sheet(ctx context.Context, tx Session, me Person, p d.Paper) (PaperSheet, error) {
	one := []PaperSheet{{Paper: p, Mine: p.Author == me.Staff}}
	err := s.sittings(ctx, tx, me, []value.ID{p.ID}, one)
	return one[0], err
}

func (s *Service) Paper(ctx context.Context, id value.ID) (PaperSheet, error) {
	me, subjects, err := s.reader(ctx, ReadPapers)
	if err != nil {
		return PaperSheet{}, err
	}
	var out PaperSheet
	err = s.Store.Within(ctx, false, func(tx Session) error {
		p, err := load(ctx, tx, me, subjects, id, false)
		if err != nil {
			return err
		}
		out, err = s.sheet(ctx, tx, me, p)
		return err
	})
	return out, err
}

// change runs one write on the caller's own paper.
func (s *Service) change(ctx context.Context, id value.ID, version int32, status string, fn func(tx Session, me Person, subjects []value.ID, p *d.Paper) (Change, error)) (PaperSheet, error) {
	me, subjects, err := s.writer(ctx, ReadPapers)
	if err != nil {
		return PaperSheet{}, err
	}
	var out PaperSheet
	err = s.Store.Within(ctx, true, func(tx Session) error {
		p, err := load(ctx, tx, me, subjects, id, true)
		if err != nil {
			return err
		}
		if p.Author != me.Staff {
			return d.ErrNotFound
		}
		if p.Version != version {
			return &d.VersionError{Current: p.Version}
		}
		if p.Status != status {
			return d.ErrState
		}
		c, err := fn(tx, me, subjects, &p)
		if err != nil {
			return err
		}
		c.Target, c.ID = "exam.paper", p.ID
		if err := tx.Record(ctx, c); err != nil {
			return err
		}
		out, err = s.sheet(ctx, tx, me, p)
		return err
	})
	return out, err
}

// Pick is one question of a paper as a person saves it.
type Pick struct {
	Question value.ID
	Points   int32
}

// SavePaper replaces a draft. Its subject stays.
func (s *Service) SavePaper(ctx context.Context, version int32, next d.Paper, picks []Pick) (PaperSheet, error) {
	next, err := next.Clean()
	if err != nil {
		return PaperSheet{}, err
	}
	if len(picks) > d.MostItems {
		return PaperSheet{}, &d.FieldError{Field: "body.items", Message: "Paling banyak 100 soal"}
	}
	return s.change(ctx, next.ID, version, d.Draft, func(tx Session, me Person, subjects []value.ID, p *d.Paper) (Change, error) {
		p.Grade, p.Title, p.Minutes, p.Instructions, p.Shared = next.Grade, next.Title, next.Minutes, next.Instructions, next.Shared
		given, err := tx.Sittings(ctx, []value.ID{p.ID})
		if err != nil {
			return Change{}, err
		}
		// Colleagues who planned it for a class keep reading it.
		p.Shared = p.Shared || len(given) > 0
		items, err := pick(ctx, tx, me, subjects, *p, picks)
		if err != nil {
			return Change{}, err
		}
		p.Items = items
		if err := tx.SavePaper(ctx, p); err != nil {
			return Change{}, err
		}
		return Change{Action: "exam.paper.update", Fields: map[string]any{"questions": len(items), "minutes": p.Minutes, "shared": p.Shared}}, tx.SaveItems(ctx, *p)
	})
}

// pick finds the questions of a paper. One that is on it already stays, also when its author stopped sharing it.
func pick(ctx context.Context, tx Session, me Person, subjects []value.ID, p d.Paper, picks []Pick) ([]d.Item, error) {
	known := map[value.ID]d.Item{}
	for _, i := range p.Items {
		known[i.Question.ID] = i
	}
	var fresh []value.ID
	seen := map[value.ID]bool{}
	for _, x := range picks {
		if seen[x.Question] || x.Points < 1 || x.Points > 100 {
			return nil, d.ErrQuestion
		}
		seen[x.Question] = true
		if _, ok := known[x.Question]; !ok {
			fresh = append(fresh, x.Question)
		}
	}
	if len(fresh) > 0 {
		found, err := tx.Questions(ctx, QuestionFilter{Reader: me, Subjects: subjects, IDs: fresh, Subject: p.Subject, Limit: len(fresh)})
		if err != nil {
			return nil, err
		}
		if len(found) != len(fresh) {
			return nil, d.ErrQuestion
		}
		for _, q := range found {
			known[q.ID] = d.Item{ID: value.NewID(), Question: q}
		}
	}
	out := make([]d.Item, len(picks))
	for i, x := range picks {
		out[i] = known[x.Question]
		out[i].Points = x.Points
	}
	return out, nil
}

// Finalize freezes the questions into the paper.
func (s *Service) Finalize(ctx context.Context, id value.ID, version int32) (PaperSheet, error) {
	return s.change(ctx, id, version, d.Draft, func(tx Session, _ Person, _ []value.ID, p *d.Paper) (Change, error) {
		if len(p.Items) == 0 {
			return Change{}, d.ErrEmpty
		}
		p.Status = d.Final
		if err := tx.SavePaper(ctx, p); err != nil {
			return Change{}, err
		}
		return Change{Action: "exam.paper.finalize", Fields: map[string]any{"status": p.Status, "questions": len(p.Items)}}, tx.Freeze(ctx, *p, true)
	})
}

// Reopen makes a final paper a draft again while nobody has recorded an answer.
func (s *Service) Reopen(ctx context.Context, id value.ID, version int32) (PaperSheet, error) {
	return s.change(ctx, id, version, d.Final, func(tx Session, _ Person, _ []value.ID, p *d.Paper) (Change, error) {
		rows, err := tx.Sittings(ctx, []value.ID{p.ID})
		if err != nil {
			return Change{}, err
		}
		if slices.ContainsFunc(rows, func(r Progress) bool { return r.Started > 0 }) {
			return Change{}, d.ErrHasAnswers
		}
		p.Status = d.Draft
		if err := tx.SavePaper(ctx, p); err != nil {
			return Change{}, err
		}
		if err := tx.Freeze(ctx, *p, false); err != nil {
			return Change{}, err
		}
		p.Items, err = tx.Items(ctx, p.ID)
		return Change{Action: "exam.paper.reopen", Fields: map[string]any{"status": p.Status}}, err
	})
}

// DiscardPaper removes a draft that no class was given.
func (s *Service) DiscardPaper(ctx context.Context, id value.ID, version int32) error {
	_, err := s.change(ctx, id, version, d.Draft, func(tx Session, _ Person, _ []value.ID, p *d.Paper) (Change, error) {
		rows, err := tx.Sittings(ctx, []value.ID{p.ID})
		if err != nil {
			return Change{}, err
		}
		if len(rows) > 0 {
			return Change{}, d.ErrState
		}
		return Change{Action: "exam.paper.discard"}, tx.RemovePaper(ctx, p.ID)
	})
	return err
}
