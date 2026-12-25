package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// Choices is what an operator may choose from when preparing a wave.
type Choices struct {
	Parts   []form.Part
	Presets []d.Preset
	Preset  string // the one for the level of the unit, empty when it has none
	// Untested names the grade levels without a test or marks: none, first or all (0059/FR-015).
	Untested string
}

// Choices lists the questions, papers and presets a wave may use (0059/FR-005).
func (s *Service) Choices(ctx context.Context) (Choices, error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return Choices{}, err
	}
	level, err := s.School.Level(ctx)
	if err != nil {
		return Choices{}, err
	}
	untested := "none"
	switch {
	case d.Untested(level, false):
		untested = "all"
	case d.Untested(level, true):
		untested = "first"
	}
	parts := s.catalogue()
	return Choices{Untested: untested, Parts: parts, Presets: d.Presets(parts), Preset: d.PresetFor(level)}, nil
}

// Given is the whole form of one child with the answers the caller may see.
type Given struct {
	Sections []d.Section
	Answers  []d.Answers
	Missing  []string
	Version  int32    // of the application
	Hidden   []string // sensitive parts whose answers are left out
}

// given leaves out the answers of sensitive parts unless open says otherwise.
func given(sections []d.Section, answers []d.Answers, version int32, open func(part string) bool) Given {
	out := Given{Sections: sections, Missing: d.Missing(d.AtRegistration(sections), answers), Version: version}
	for _, x := range sections {
		if x.Sensitive && !open(x.Key) {
			out.Hidden = append(out.Hidden, x.Key)
		}
	}
	out.Answers = slices.DeleteFunc(slices.Clone(answers), func(a d.Answers) bool { return slices.Contains(out.Hidden, a.Part) })
	return out
}

// ApplicationAnswers reads what a family wrote (0059/FR-011). The sensitive parts come only when asked for, and each read of them is audited
// under a name of its own.
func (s *Service) ApplicationAnswers(ctx context.Context, id value.ID, sensitive bool) (Given, error) {
	return s.readAnswers(ctx, id, sensitive, applicationKind, "ApplicationAnswers", s.School.Caller, func(q Session) (d.Owner, value.ID, int32, error) {
		a, err := q.Application(ctx, id)
		if err == nil && a.Erased {
			err = d.ErrNotFound
		}
		return a.Owner(), a.Intake, a.Version, err
	})
}

// SubmissionAnswers reads the answers of a form that a family sent, before the office takes it in.
func (s *Service) SubmissionAnswers(ctx context.Context, id value.ID, sensitive bool) (Given, error) {
	return s.readAnswers(ctx, id, sensitive, submissionKind, "SubmissionAnswers", s.caller, func(q Session) (d.Owner, value.ID, int32, error) {
		x, err := q.Submission(ctx, id)
		if err == nil && x.Erased {
			err = d.ErrNotFound
		}
		return d.Owner{Submission: &x.ID}, x.Intake, x.Version, err
	})
}

func (s *Service) readAnswers(ctx context.Context, id value.ID, sensitive bool, kind, operation string, allowed func(context.Context) (d.Person, error),
	find func(Session) (d.Owner, value.ID, int32, error),
) (Given, error) {
	if _, err := allowed(ctx); err != nil {
		return Given{}, err
	}
	operation = "get" + operation
	if sensitive {
		if err := s.School.Sensitive(ctx, false); err != nil {
			return Given{}, err
		}
		operation += "Sensitive"
	}
	var out Given
	err := s.Store.Within(ctx, false, func(q Session) error {
		of, intake, version, err := find(q)
		if err != nil {
			return err
		}
		i, err := one(q.Intakes(ctx, intake, s.today()))
		if err != nil {
			return err
		}
		answers, err := q.Answers(ctx, of)
		out = given(s.Sections(i), answers, version, func(string) bool { return sensitive })
		return err
	})
	if err != nil {
		return Given{}, err
	}
	return out, s.School.Seen(ctx, operation, kind, []value.ID{id})
}

// SaveApplicationAnswers writes one part for a family at the counter (0059/FR-011). It may stay incomplete; the application names what is
// missing.
func (s *Service) SaveApplicationAnswers(ctx context.Context, id value.ID, version int32, in PartAnswers) (Given, error) {
	var out Given
	_, _, err := s.edit(ctx, id, version, func(q Session, i d.Intake, a *d.Application, by d.Person) error {
		if !a.Live(s.today()) || a.Status == d.Enrolled {
			return d.ErrState
		}
		answers, err := q.Answers(ctx, a.Owner())
		if err != nil {
			return err
		}
		section, old, err := partOf(s.Sections(i), answers, in.Part)
		if err != nil {
			return err
		}
		if section.Sensitive {
			if err := s.School.Sensitive(ctx, true); err != nil {
				return err
			}
		}
		next, err := section.Fill(old, in.Values, in.Agreed, by.At)
		if err != nil {
			return err
		}
		if err := q.SaveAnswers(ctx, a.Owner(), next, by.At); err != nil {
			return err
		}
		if err := q.Touch(ctx, a.ID); err != nil {
			return err
		}
		if answers, err = q.Answers(ctx, a.Owner()); err != nil {
			return err
		}
		out = given(s.Sections(i), answers, version+1, func(part string) bool { return part == in.Part })
		return q.Record(ctx, Change{Action: "admission.application.review", Target: applicationKind, ID: a.ID, Fields: map[string]any{"part": in.Part}})
	})
	return out, err
}
