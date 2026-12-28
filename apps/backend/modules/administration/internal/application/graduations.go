package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
)

const graduationTarget = "administration.graduation"

// GraduationForm is what the office enters. Pupils carry only their ID, decision and marks.
type GraduationForm struct {
	DecidedOn value.Date
	Classes   []value.ID
	Subjects  []string
	Pupils    []d.Graduate
}

// Graduations lists every school year that has one, newest first.
func (s *Service) Graduations(ctx context.Context) (out []GraduationLine, err error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return nil, err
	}
	err = s.Store.Graduations(ctx, false, func(tx Graduations) (e error) {
		out, e = tx.Graduations(ctx)
		return e
	})
	return out, err
}

// enrol gives an unissued graduation the pupils its classes have now, so that nobody decides on an old list.
func (s *Service) enrol(ctx context.Context, g *d.Graduation) error {
	if g.State == d.Issued {
		return nil
	}
	roster, err := s.School.Roster(ctx, g.SchoolYear, g.Classes, g.DecidedOn)
	if err != nil {
		return err
	}
	g.Enrol(roster)
	return nil
}

func pupilIDs(g d.Graduation) []value.ID {
	out := make([]value.ID, len(g.Pupils))
	for i, p := range g.Pupils {
		out[i] = p.ID
	}
	return out
}

// shown adds the letterhead of the day of the decision to a graduation without its own, and records the read.
func (s *Service) shown(ctx context.Context, g d.Graduation) (d.Graduation, error) {
	if g.State != d.Issued {
		head, err := s.School.Head(ctx, g.DecidedOn)
		if err != nil {
			return g, err
		}
		g.Head = &head
	}
	return g, s.School.Seen(ctx, "getGraduation", pupilIDs(g))
}

// read finds a graduation with its pupils of today.
func (s *Service) read(ctx context.Context, id value.ID) (g d.Graduation, err error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return g, err
	}
	if err := s.Store.Graduations(ctx, false, func(tx Graduations) (e error) {
		g, e = tx.Graduation(ctx, id, false)
		return e
	}); err != nil {
		return g, err
	}
	return g, s.enrol(ctx, &g)
}

// Graduation reads one graduation with everybody it is about.
func (s *Service) Graduation(ctx context.Context, id value.ID) (d.Graduation, error) {
	g, err := s.read(ctx, id)
	if err != nil {
		return g, err
	}
	return s.shown(ctx, g)
}

// GraduationOf reads how one pupil graduated, for the master register. It has no pupils when the school issued nothing.
func (s *Service) GraduationOf(ctx context.Context, student value.ID) (g d.Graduation, err error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return g, err
	}
	err = s.Store.Graduations(ctx, false, func(tx Graduations) (e error) {
		g, e = tx.GraduationOf(ctx, student)
		return e
	})
	if errors.Is(err, d.ErrNotFound) {
		return d.Graduation{}, nil
	}
	if err != nil {
		return g, err
	}
	return g, s.School.Seen(ctx, "getPupilGraduation", []value.ID{student})
}

func (s *Service) entered(ctx context.Context, f GraduationForm) (d.Graduation, error) {
	g := d.Graduation{DecidedOn: f.DecidedOn, Classes: f.Classes, Subjects: f.Subjects, Pupils: f.Pupils, State: d.Draft, Version: 1}
	if err := g.Clean(); err != nil {
		return g, err
	}
	year, err := s.School.YearOn(ctx, f.DecidedOn)
	g.SchoolYear, g.YearName = year.ID, year.Name
	return g, err
}

// AddGraduation starts the graduation of the school year of the decision.
func (s *Service) AddGraduation(ctx context.Context, key string, form GraduationForm) (d.Graduation, bool, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return d.Graduation{}, false, err
	}
	// Cleaning can trim subject names. Compare the original request, before enrolment.
	f := form
	f.Subjects = slices.Clone(form.Subjects)
	prepared, err := s.entered(ctx, f)
	if err != nil {
		return prepared, false, err
	}
	if err := s.enrol(ctx, &prepared); err != nil {
		return prepared, false, err
	}
	head, err := s.School.Head(ctx, prepared.DecidedOn)
	if err != nil {
		return prepared, false, err
	}
	req := Creation{By: me.Account, Target: graduationTarget, Key: key}
	var g d.Graduation
	var replay bool
	err = s.Store.Graduations(ctx, true, func(tx Graduations) error {
		var e error
		replay, e = tx.CreateOnce(ctx, req, form, &g, func() error {
			g = prepared
			g.ID, g.Head = value.NewID(), &head
			if err := tx.AddGraduation(ctx, g, me.Account); err != nil {
				return err
			}
			return tx.Record(ctx, Change{Action: "administration.graduation.create", Target: graduationTarget, ID: g.ID, Fields: map[string]any{"pupils": len(g.Pupils)}})
		})
		return e
	})
	if err != nil {
		return g, false, err
	}
	return g, replay, s.School.Seen(ctx, "getGraduation", pupilIDs(g))
}

// change runs one step of a graduation at the version the caller read, and records it.
func (s *Service) change(ctx context.Context, id value.ID, version int32, action string, step func(Graduations, *d.Graduation) error) (d.Graduation, error) {
	// The pupils are read before the transaction, so that it never waits for another module.
	g, err := s.read(ctx, id)
	if err != nil {
		return g, err
	}
	if err := s.Store.Graduations(ctx, true, func(tx Graduations) error {
		now, err := tx.Graduation(ctx, id, true)
		if err != nil {
			return err
		}
		if err := atVersion(now.Version, version); err != nil {
			return err
		}
		// It moved between the read and the lock.
		if err := atVersion(now.Version, g.Version); err != nil {
			return err
		}
		if err := step(tx, &g); err != nil {
			return err
		}
		if err := tx.SaveGraduation(ctx, g); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "administration.graduation." + action, Target: graduationTarget, ID: id, Fields: map[string]any{"status": string(g.State), "pupils": len(g.Pupils)}})
	}); err != nil {
		return g, err
	}
	return s.shown(ctx, g)
}

// SaveGraduation replaces the draft.
func (s *Service) SaveGraduation(ctx context.Context, id value.ID, version int32, f GraduationForm) (d.Graduation, error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return d.Graduation{}, err
	}
	to, err := s.entered(ctx, f)
	if err != nil {
		return to, err
	}
	roster, err := s.School.Roster(ctx, to.SchoolYear, to.Classes, to.DecidedOn)
	if err != nil {
		return to, err
	}
	return s.change(ctx, id, version, "update", func(_ Graduations, g *d.Graduation) error {
		if err := g.Edit(to); err != nil {
			return err
		}
		g.Enrol(roster)
		return nil
	})
}

// SubmitGraduation asks the principal to decide.
func (s *Service) SubmitGraduation(ctx context.Context, id value.ID, version int32) (d.Graduation, error) {
	return s.change(ctx, id, version, "submit", func(_ Graduations, g *d.Graduation) error { return g.Submit() })
}

// ReturnGraduation sends it back to the office, also after it was issued.
func (s *Service) ReturnGraduation(ctx context.Context, id value.ID, version int32, reason string) (d.Graduation, error) {
	return s.change(ctx, id, version, "return", func(_ Graduations, g *d.Graduation) error { return g.Return(reason) })
}

// SaveDiplomas records the national diploma numbers.
func (s *Service) SaveDiplomas(ctx context.Context, id value.ID, version int32, numbers map[value.ID]string) (d.Graduation, error) {
	return s.change(ctx, id, version, "diplomas", func(_ Graduations, g *d.Graduation) error { return g.SetDiplomas(numbers) })
}

// IssueGraduation numbers the decision and the documents of every graduate. A document that has a number keeps it.
func (s *Service) IssueGraduation(ctx context.Context, id value.ID, version int32) (d.Graduation, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return d.Graduation{}, err
	}
	draft, err := s.read(ctx, id)
	if err != nil {
		return draft, err
	}
	head, err := s.School.Head(ctx, draft.DecidedOn)
	if err != nil {
		return draft, err
	}
	return s.change(ctx, id, version, "issue", func(tx Graduations, g *d.Graduation) error {
		if err := g.Issue(head, me.Today); err != nil {
			return err
		}
		return number(ctx, tx, g)
	})
}

func number(ctx context.Context, tx Office, g *d.Graduation) error {
	give := func(to *string, series Series, on value.Date) (err error) {
		if *to == "" {
			*to, err = tx.Number(ctx, series, on)
		}
		return err
	}
	if err := give(&g.Number, LetterSeries, g.DecidedOn); err != nil {
		return err
	}
	for i := range g.Pupils {
		if g.Pupils[i].Passed() {
			if err := give(&g.Pupils[i].LetterNumber, LetterSeries, g.DecidedOn); err != nil {
				return err
			}
		}
	}
	for i := range g.Pupils {
		if g.Pupils[i].Passed() {
			if err := give(&g.Pupils[i].TranscriptNumber, TranscriptSeries, *g.IssuedOn); err != nil {
				return err
			}
		}
	}
	return nil
}

// Averages are the marks report cards give, for the office to check.
type Averages struct {
	Subjects []string
	Marks    map[value.ID][]*int32 // by subject, in hundredths
}

// AverageCards averages every issued report card per subject and pupil.
func (s *Service) AverageCards(ctx context.Context, id value.ID) (Averages, error) {
	g, err := s.read(ctx, id)
	if err != nil {
		return Averages{}, err
	}
	pupils := pupilIDs(g)
	scores, err := s.School.Scores(ctx, pupils)
	if err != nil {
		return Averages{}, err
	}
	return average(pupils, scores), s.School.Seen(ctx, "averageReportCards", pupils)
}

func average(pupils []value.ID, scores map[value.ID][]Scored) Averages {
	out := Averages{Marks: make(map[value.ID][]*int32, len(pupils))}
	at := map[string]int{}
	for _, pupil := range pupils {
		for _, x := range scores[pupil] {
			if _, ok := at[x.Subject]; !ok {
				at[x.Subject] = len(out.Subjects)
				out.Subjects = append(out.Subjects, x.Subject)
			}
		}
	}
	for _, pupil := range pupils {
		all := make([][]int32, len(out.Subjects))
		for _, x := range scores[pupil] {
			all[at[x.Subject]] = append(all[at[x.Subject]], x.Score*(d.MaxMark/100))
		}
		marks := make([]*int32, len(all))
		for i, m := range all {
			marks[i] = d.Mean(m)
		}
		out.Marks[pupil] = marks
	}
	return out
}
