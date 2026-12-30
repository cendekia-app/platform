package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// RubricPage is a page of the unit's rubrics. Me marks the caller's own.
type RubricPage struct {
	Items []d.Rubric
	Me    value.ID
	More  bool
}

// Rubrics lists the rubrics of the unit, newest first.
func (s *Service) Rubrics(ctx context.Context, before value.ID, limit int) (RubricPage, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return RubricPage{}, err
	}
	out := RubricPage{Me: me.Staff}
	err = s.Store.Within(ctx, false, func(tx Session) (e error) {
		out.Items, e = tx.Rubrics(ctx, before, limit+1)
		return e
	})
	if out.More = len(out.Items) > limit; out.More {
		out.Items = out.Items[:limit]
	}
	return out, err
}

// author is the caller as somebody who writes rubrics.
func (s *Service) author(ctx context.Context) (d.Person, error) {
	me, err := s.School.Caller(ctx)
	if err == nil && me.Staff == (value.ID{}) {
		err = d.ErrNoStaff
	}
	return me, err
}

func recordRubric(ctx context.Context, tx Session, action string, r d.Rubric) error {
	return tx.Record(ctx, Change{Action: action, Target: "grading.rubric", ID: r.ID, Fields: map[string]any{"criteria": len(r.Criteria), "retired": r.Retired}})
}

// AddRubric keeps a new rubric, also a copy of another one. A repeated key returns the first.
func (s *Service) AddRubric(ctx context.Context, key string, r d.Rubric) (d.Rubric, bool, error) {
	me, err := s.author(ctx)
	if err != nil {
		return d.Rubric{}, false, err
	}
	if r, err = r.Clean(); err != nil {
		return d.Rubric{}, false, err
	}
	r.ID, r.Author, r.Retired, r.Version = value.NewID(), me.Staff, false, 1
	replay := false
	err = s.Store.Within(ctx, true, func(tx Session) error {
		first, added, err := tx.AddRubric(ctx, r, key)
		if err != nil {
			return err
		}
		// The first answer again, also when the rubric changed since.
		r.ID, replay = first, !added
		if replay {
			return nil
		}
		return recordRubric(ctx, tx, "grading.rubric.create", r)
	})
	return r, replay, err
}

// SaveRubric changes or retires the caller's own. Copies already on work stay as they are.
func (s *Service) SaveRubric(ctx context.Context, version int32, next d.Rubric) (d.Rubric, error) {
	me, err := s.author(ctx)
	if err != nil {
		return d.Rubric{}, err
	}
	if next, err = next.Clean(); err != nil {
		return d.Rubric{}, err
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		held, err := tx.Rubric(ctx, next.ID)
		if err != nil {
			return err
		}
		if held.Author != me.Staff {
			return d.ErrNotFound
		}
		if held.Version != version {
			return &d.VersionError{Current: held.Version}
		}
		next.Author, next.Version = held.Author, held.Version
		if err := tx.SaveRubric(ctx, &next); err != nil {
			return err
		}
		return recordRubric(ctx, tx, "grading.rubric.update", next)
	})
	return next, err
}

// assessmentRubrics maps the assessments of a book to the rubric on them.
func assessmentRubrics(ctx context.Context, tx Session, b d.Book) (map[value.ID]d.RubricUse, error) {
	if len(b.Plan.Assessments) == 0 {
		return nil, nil
	}
	works := make([]value.ID, len(b.Plan.Assessments))
	for i, a := range b.Plan.Assessments {
		works[i] = a.ID
	}
	uses, err := tx.Uses().On(ctx, d.OnAssessment, works)
	out := make(map[value.ID]d.RubricUse, len(uses))
	for _, u := range uses {
		out[u.ID] = u
	}
	return out, err
}

// judge turns the levels picked into scores, refuses a number that differs from them and checks every mark. It returns
// the levels to keep.
func (sheet *Sheet) judge(marks []d.Mark, levels [][]int32) (map[d.Work]map[value.ID][]int32, error) {
	out := map[d.Work]map[value.ID][]int32{}
	for i := range marks {
		m := &marks[i]
		var chosen []int32
		if i < len(levels) {
			chosen = levels[i]
		}
		var use *d.RubricUse
		if u, ok := sheet.Rubrics[m.Assessment]; ok {
			use = &u
		}
		var keep []int32
		if !m.Excused || chosen != nil {
			score, kept, err := use.Judge(m.Student, chosen, m.Score)
			if err != nil {
				return nil, err
			}
			m.Score, keep = score, kept
		}
		if err := m.Check(); err != nil {
			return nil, err
		}
		if use == nil {
			continue
		}
		if out[use.Work] == nil {
			out[use.Work] = map[value.ID][]int32{}
		}
		out[use.Work][m.Student] = keep
	}
	return out, nil
}

// SetAssessmentRubric puts a rubric on a column the teacher fills in, or takes it off with a zero rubric.
func (s *Service) SetAssessmentRubric(ctx context.Context, teaching, semester value.ID, version int32, assessment, rubric value.ID) (Sheet, error) {
	return s.change(ctx, teaching, semester, version, true, func(tx Session, sheet *Sheet) (Change, error) {
		if sheet.Book.Status != d.Open {
			return Change{}, d.ErrLocked
		}
		var found *d.Assessment
		for i, a := range sheet.Book.Plan.Assessments {
			if a.ID == assessment {
				found = &sheet.Book.Plan.Assessments[i]
			}
		}
		if found == nil {
			return Change{}, d.ErrNotFound
		}
		if found.Source != nil {
			return Change{}, d.ErrRubricSourced
		}
		// Every stored score counts, also of a pupil who left the class.
		given, err := tx.Results(ctx, sheet.Book.ID)
		if err != nil {
			return Change{}, err
		}
		scored := false
		for _, marks := range given.Marks {
			scored = scored || marks[assessment].Score != nil
		}
		if err := tx.Uses().Put(ctx, d.Work{Kind: d.OnAssessment, ID: assessment}, rubric, d.MostPoints, scored); err != nil {
			return Change{}, err
		}
		return Change{Action: "grading.gradebook.rubric", Fields: map[string]any{"attached": rubric != (value.ID{})}}, tx.SaveBook(ctx, &sheet.Book, d.Person{})
	})
}

// publishRubrics freezes what families read about the rubric columns of a class that gets its report cards. A pupil who
// left the class before gets no card here, so nothing of theirs is published.
func publishRubrics(ctx context.Context, tx Session, sheet ReportSheet) error {
	heads := map[value.ID]d.Heading{}
	var works []value.ID
	for _, line := range sheet.Books {
		for _, a := range line.Book.Plan.Assessments {
			heads[a.ID] = d.Heading{Title: a.Title, Subject: line.Teaching.Subject, SchoolYear: sheet.Term.YearName, Semester: sheet.Term.Number}
			works = append(works, a.ID)
		}
	}
	if len(works) == 0 {
		return nil
	}
	uses, err := tx.Uses().On(ctx, d.OnAssessment, works)
	if err != nil {
		return err
	}
	pupils := make([]value.ID, len(sheet.Pupils))
	for i, p := range sheet.Pupils {
		pupils[i] = p.Pupil.ID
	}
	for _, u := range uses {
		if err := tx.Uses().Publish(ctx, d.OnAssessment, u.ID, d.Publication{Heading: heads[u.ID], Pupils: pupils}); err != nil {
			return err
		}
	}
	return nil
}
