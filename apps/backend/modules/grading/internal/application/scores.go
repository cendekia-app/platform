package application

import (
	"context"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// BookLine is one subject of a class in a list. Done counts the pupils with everything filled in.
type BookLine struct {
	Teaching Teaching
	Class    Class
	Book     d.Book
	Pupils   int
	Done     int
	Mine     bool
}

// Row is one pupil in a book. Text is the teacher's own description, empty when it is composed.
type Row struct {
	Pupil    Pupil
	Marks    map[value.ID]d.Mark
	Final    *int32
	Composed string
	// ComposedEnglish is set for a subject with an English name.
	ComposedEnglish string
	Text            string
	Done            bool
}

// Sheet is one subject of a class with every pupil.
type Sheet struct {
	BookLine
	Term   Term
	Rows   []Row
	Report d.Report
	// Rubrics are those on the assessments, by assessment.
	Rubrics map[value.ID]d.RubricUse
	// CanReturn means the caller may open a submitted book again.
	CanReturn bool
}

func (r Reach) covers(class value.ID) bool { return r.All || slices.Contains(r.Classes, class) }

func (t Term) class(id value.ID) (Class, bool) {
	i := slices.IndexFunc(t.Classes, func(c Class) bool { return c.ID == id })
	if i < 0 {
		return Class{}, false
	}
	return t.Classes[i], true
}

func ids(rows []Teaching) []value.ID {
	out := make([]value.ID, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

func bookOf(books map[value.ID]d.Book, t Teaching, semester value.ID) d.Book {
	if b, ok := books[t.ID]; ok {
		return b
	}
	return d.Book{Teaching: t.ID, Semester: semester, Class: t.Class, Plan: d.DefaultPlan(), Status: d.Open}
}

// rows puts the pupils of a class beside what is recorded for them.
func rows(t Teaching, b d.Book, pupils []Pupil, r Results) ([]Row, int) {
	out := make([]Row, len(pupils))
	done := 0
	for i, p := range pupils {
		marks := r.Marks[p.ID]
		row := Row{Pupil: p, Marks: marks, Text: r.Texts[p.ID]}
		if t.Reporting == Narrative {
			row.Done = row.Text != ""
		} else {
			row.Final, row.Composed, row.Done = b.Plan.Final(marks), b.Plan.Describe(marks), b.Plan.Complete(marks)
			if t.SubjectEnglish != "" {
				row.ComposedEnglish = b.Plan.DescribeEnglish(marks)
			}
		}
		if row.Done {
			done++
		}
		out[i] = row
	}
	return out, done
}

// Books lists the caller's own subjects of a semester, or every subject of a class the caller may read.
func (s *Service) Books(ctx context.Context, semester, class value.ID) (Term, []BookLine, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return Term{}, nil, err
	}
	term, err := s.School.Term(ctx, semester)
	if err != nil {
		return term, nil, err
	}
	reach, err := s.School.Reach(ctx, ReadScores, term.On)
	if err != nil {
		return term, nil, err
	}
	f := TeachingFilter{Year: term.SchoolYear, Class: class}
	if class == (value.ID{}) {
		if me.Staff == (value.ID{}) {
			return term, nil, nil
		}
		f.Staff = me.Staff
	}
	teaching, err := s.School.Teaching(ctx, f)
	if err != nil {
		return term, nil, err
	}
	out, pupils, err := s.lines(ctx, me, term, reach, teaching)
	if err != nil {
		return term, nil, err
	}
	err = s.Store.Within(ctx, false, func(tx Session) error {
		books, err := tx.Books(ctx, semester, ids(teaching))
		if err != nil {
			return err
		}
		for i := range out {
			if err := out[i].count(ctx, tx, books, pupils[out[i].Class.ID], semester); err != nil {
				return err
			}
		}
		return nil
	})
	return term, out, err
}

// lines keeps the subjects the caller may read, with the pupils of their classes.
func (s *Service) lines(ctx context.Context, me d.Person, term Term, reach Reach, teaching []Teaching) ([]BookLine, map[value.ID][]Pupil, error) {
	var out []BookLine
	pupils := map[value.ID][]Pupil{}
	for _, t := range teaching {
		c, ok := term.class(t.Class)
		if !ok || t.Staff != me.Staff && !reach.covers(t.Class) {
			continue
		}
		if _, ok := pupils[c.ID]; !ok {
			list, err := s.School.Pupils(ctx, c.ID, term.On)
			if err != nil {
				return nil, nil, err
			}
			pupils[c.ID] = list
		}
		out = append(out, BookLine{Teaching: t, Class: c, Pupils: len(pupils[c.ID]), Mine: t.Staff == me.Staff})
	}
	return out, pupils, nil
}

func (line *BookLine) count(ctx context.Context, tx Session, books map[value.ID]d.Book, pupils []Pupil, semester value.ID) error {
	line.Book = bookOf(books, line.Teaching, semester)
	if line.Book.Version == 0 {
		return nil
	}
	r, err := tx.Results(ctx, line.Book.ID)
	if err != nil {
		return err
	}
	_, line.Done = rows(line.Teaching, line.Book, pupils, r)
	return nil
}

// open finds a subject the caller may read, with the pupils of its class.
func (s *Service) open(ctx context.Context, teaching, semester value.ID) (Sheet, []Pupil, error) {
	var sheet Sheet
	me, err := s.School.Caller(ctx)
	if err != nil {
		return sheet, nil, err
	}
	if sheet.Term, err = s.School.Term(ctx, semester); err != nil {
		return sheet, nil, err
	}
	found, err := s.School.Teaching(ctx, TeachingFilter{ID: teaching, Year: sheet.Term.SchoolYear})
	if err != nil {
		return sheet, nil, err
	}
	if teaching == (value.ID{}) || len(found) != 1 {
		return sheet, nil, d.ErrNotFound
	}
	sheet.Teaching = found[0]
	class, ok := sheet.Term.class(sheet.Teaching.Class)
	if !ok {
		return sheet, nil, d.ErrNotFound
	}
	sheet.Class, sheet.Mine = class, sheet.Teaching.Staff == me.Staff && me.Staff != (value.ID{})
	if !sheet.Mine {
		reach, err := s.School.Reach(ctx, ReadScores, sheet.Term.On)
		if err != nil {
			return sheet, nil, err
		}
		if !reach.covers(class.ID) {
			return sheet, nil, d.ErrNotFound
		}
	}
	pupils, err := s.School.Pupils(ctx, class.ID, sheet.Term.On)
	return sheet, pupils, err
}

func (sheet *Sheet) load(ctx context.Context, tx Session, pupils []Pupil) error {
	books, err := tx.Books(ctx, sheet.Term.ID, []value.ID{sheet.Teaching.ID})
	if err != nil {
		return err
	}
	reports, err := tx.Reports(ctx, sheet.Term.ID)
	if err != nil {
		return err
	}
	sheet.Report = reportOf(reports, sheet.Class.ID, sheet.Term.ID)
	sheet.Book = bookOf(books, sheet.Teaching, sheet.Term.ID)
	var r Results
	if sheet.Book.Version > 0 {
		if r, err = tx.Results(ctx, sheet.Book.ID); err != nil {
			return err
		}
	}
	sheet.Pupils = len(pupils)
	sheet.Rows, sheet.Done = rows(sheet.Teaching, sheet.Book, pupils, r)
	sheet.Rubrics, err = assessmentRubrics(ctx, tx, sheet.Book)
	return err
}

// Book opens one subject of a class.
func (s *Service) Book(ctx context.Context, teaching, semester value.ID) (Sheet, error) {
	sheet, pupils, err := s.open(ctx, teaching, semester)
	if err != nil {
		return sheet, err
	}
	if err := s.Store.Within(ctx, false, func(tx Session) error { return sheet.load(ctx, tx, pupils) }); err != nil {
		return sheet, err
	}
	if sheet.Book.Status == d.Submitted && sheet.Report.Status == d.Draft {
		// Only whoever holds the permission learns that they may return it; everyone else reads.
		if reach, err := s.School.Reach(ctx, ReturnScores, sheet.Term.On); err == nil {
			sheet.CanReturn = reach.covers(sheet.Class.ID)
		}
	}
	seen := make([]value.ID, len(pupils))
	for i, p := range pupils {
		seen[i] = p.ID
	}
	return sheet, s.School.Seen(ctx, "getGradebook", seen)
}

// change runs one write on a subject under the locks of its class: the teacher's own, or one the caller may return.
func (s *Service) change(ctx context.Context, teaching, semester value.ID, version int32, own bool, fn func(tx Session, sheet *Sheet) (Change, error)) (Sheet, error) {
	sheet, pupils, err := s.open(ctx, teaching, semester)
	if err != nil {
		return sheet, err
	}
	if own && !sheet.Mine {
		return sheet, d.ErrNotFound
	}
	if !own {
		reach, err := s.School.Reach(ctx, ReturnScores, sheet.Term.On)
		if err != nil {
			return sheet, err
		}
		if !reach.covers(sheet.Class.ID) {
			return sheet, d.ErrNotFound
		}
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		if err := tx.Hold(ctx, sheet.Class.ID, semester); err != nil {
			return err
		}
		if err := sheet.load(ctx, tx, pupils); err != nil {
			return err
		}
		if version != anyVersion && sheet.Book.Version != version {
			return &d.VersionError{Current: sheet.Book.Version}
		}
		if sheet.Report.Status != d.Draft {
			return d.ErrReportLocked
		}
		c, err := fn(tx, &sheet)
		if err != nil {
			return err
		}
		if c.ID = sheet.Book.ID; c.ID == (value.ID{}) {
			return d.ErrUnavailable
		}
		c.Target = "grading.gradebook"
		if err := tx.Record(ctx, c); err != nil {
			return err
		}
		return sheet.load(ctx, tx, pupils)
	})
	return sheet, err
}

// SavePlan replaces the assessments of a subject. One left out goes with its scores.
func (s *Service) SavePlan(ctx context.Context, teaching, semester value.ID, version int32, plan d.Plan) (Sheet, error) {
	plan, err := plan.Clean()
	if err != nil {
		return Sheet{}, err
	}
	return s.change(ctx, teaching, semester, version, true, func(tx Session, sheet *Sheet) (Change, error) {
		if sheet.Book.Status != d.Open {
			return Change{}, d.ErrLocked
		}
		if sheet.Teaching.Reporting == Narrative {
			return Change{}, &d.FieldError{Field: "body.assessments", Message: "Mata pelajaran ini dilaporkan dengan uraian, tanpa nilai"}
		}
		known := sheet.Book.Plan.Assessments
		used := map[value.ID]bool{}
		for i, a := range plan.Assessments {
			if a.ID == (value.ID{}) {
				plan.Assessments[i].ID = value.NewID()
				continue
			}
			if used[a.ID] || !slices.ContainsFunc(known, func(k d.Assessment) bool { return k.ID == a.ID }) {
				return Change{}, d.ErrNotFound
			}
			used[a.ID] = true
			plan.Assessments[i].Source = known[slices.IndexFunc(known, func(k d.Assessment) bool { return k.ID == a.ID })].Source
		}
		sheet.Book.Plan = plan
		if err := tx.SaveBook(ctx, &sheet.Book, d.Person{}); err != nil {
			return Change{}, err
		}
		return Change{Action: "grading.gradebook.plan", Fields: map[string]any{
			"assessments": len(plan.Assessments), "removed": len(known) - len(used), "method": plan.Method, "passing": plan.Passing,
		}}, tx.SavePlan(ctx, sheet.Book)
	})
}

// longest are the texts a teacher may write: a few sentences beside a score, a page without one.
const longest, longestNarrative = 1000, 4000

// SaveScores saves the marks and descriptions that changed. An empty text returns to the composed description. levels
// holds the rubric levels picked for the mark at the same place; the score then follows from them.
func (s *Service) SaveScores(ctx context.Context, teaching, semester value.ID, version int32, marks []d.Mark, levels [][]int32, texts map[value.ID]string) (Sheet, error) {
	return s.change(ctx, teaching, semester, version, true, func(tx Session, sheet *Sheet) (Change, error) {
		if sheet.Book.Status != d.Open {
			return Change{}, d.ErrLocked
		}
		if err := sheet.accept(marks, texts); err != nil {
			return Change{}, err
		}
		keep, err := sheet.judge(marks, levels)
		if err != nil {
			return Change{}, err
		}
		for work, chosen := range keep {
			if err := tx.Uses().Keep(ctx, work, chosen); err != nil {
				return Change{}, err
			}
		}
		if err := tx.SaveBook(ctx, &sheet.Book, d.Person{}); err != nil {
			return Change{}, err
		}
		return Change{Action: "grading.gradebook.score", Fields: map[string]any{"scores": len(marks), "descriptions": len(texts)}},
			tx.SaveMarks(ctx, sheet.Book.ID, marks, texts)
	})
}

func (sheet *Sheet) accept(marks []d.Mark, texts map[value.ID]string) error {
	here := func(id value.ID) bool {
		return slices.ContainsFunc(sheet.Rows, func(r Row) bool { return r.Pupil.ID == id })
	}
	type cell struct{ student, assessment value.ID }
	seen := map[cell]bool{}
	for _, m := range marks {
		at := cell{m.Student, m.Assessment}
		if seen[at] || !here(m.Student) || !slices.ContainsFunc(sheet.Book.Plan.Assessments, func(a d.Assessment) bool { return a.ID == m.Assessment }) {
			return d.ErrNotFound
		}
		seen[at] = true
	}
	most := longest
	if sheet.Teaching.Reporting == Narrative {
		most = longestNarrative
	}
	for id, text := range texts {
		if !here(id) {
			return d.ErrNotFound
		}
		text = strings.TrimSpace(text)
		if len([]rune(text)) > most {
			return &d.FieldError{Field: "body.descriptions", Message: "Uraian terlalu panjang"}
		}
		texts[id] = text
	}
	return nil
}

// SubmitBook hands a complete subject in.
func (s *Service) SubmitBook(ctx context.Context, teaching, semester value.ID, version int32) (Sheet, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return Sheet{}, err
	}
	return s.change(ctx, teaching, semester, version, true, func(tx Session, sheet *Sheet) (Change, error) {
		if sheet.Book.Status != d.Open {
			return Change{}, d.ErrLocked
		}
		if missing := len(sheet.Rows) - sheet.Done; missing > 0 || len(sheet.Rows) == 0 {
			return Change{}, &d.IncompleteError{Pupils: missing, Book: true}
		}
		sheet.Book.Status, sheet.Book.Reason = d.Submitted, ""
		return Change{Action: "grading.gradebook.submit", Fields: map[string]any{"status": d.Submitted, "pupils": len(sheet.Rows)}}, tx.SaveBook(ctx, &sheet.Book, me)
	})
}

// ReturnBook opens a submitted subject to its teacher again.
func (s *Service) ReturnBook(ctx context.Context, teaching, semester value.ID, version int32, reason string) (Sheet, error) {
	return s.change(ctx, teaching, semester, version, false, func(tx Session, sheet *Sheet) (Change, error) {
		if sheet.Book.Status != d.Submitted {
			return Change{}, d.ErrNotHandedIn
		}
		sheet.Book.Status, sheet.Book.Reason = d.Open, strings.TrimSpace(reason)
		return Change{Action: "grading.gradebook.return", Fields: map[string]any{"status": d.Open}}, tx.SaveBook(ctx, &sheet.Book, d.Person{})
	})
}
