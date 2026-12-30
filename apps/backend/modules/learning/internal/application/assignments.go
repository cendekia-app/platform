package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	d "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
)

// AssignmentLine is an assignment in a list.
type AssignmentLine struct {
	Progress
	ClassName string
	Subject   value.ID
	Staff     value.ID
	Mine      bool
}

type AssignmentPage struct {
	Items []AssignmentLine
	More  bool
}

// PupilRow is one pupil with what is recorded.
type PupilRow struct {
	Pupil  Pupil
	Work   d.Work
	Answer *d.Answer // nil when nothing came in on screen
	Done   bool
}

// AssignmentSheet is an assignment with every pupil of the class.
type AssignmentSheet struct {
	AssignmentLine
	Rows []PupilRow
	// Rubric is what the work is scored with, nil without one.
	Rubric *grading.RubricUse
}

// Assignments lists the caller's own, or everybody's for a principal, newest first and without pupils.
func (s *Service) Assignments(ctx context.Context, semester, before value.ID, limit int) (AssignmentPage, error) {
	me, taught, err := s.reader(ctx, ReadAssignments)
	if err != nil {
		return AssignmentPage{}, err
	}
	term, err := s.School.Term(ctx, semester)
	if err != nil {
		return AssignmentPage{}, err
	}
	var rows []Progress
	err = s.Store.Within(ctx, false, func(tx Session) (e error) {
		rows, e = tx.Assignments(ctx, AssignmentFilter{All: me.All, Teaching: pick(taught, teachingID), Semester: semester, Before: before, Limit: limit + 1})
		return e
	})
	if err != nil {
		return AssignmentPage{}, err
	}
	out := AssignmentPage{More: len(rows) > limit}
	if out.More {
		rows = rows[:limit]
	}
	out.Items, err = s.lines(ctx, me, term, rows)
	return out, err
}

// lines names the class, subject and teacher of each assignment of one school year.
func (s *Service) lines(ctx context.Context, me Person, term Term, rows []Progress) ([]AssignmentLine, error) {
	taught, err := s.School.Teaching(ctx, TeachingFilter{Year: term.SchoolYear})
	if err != nil {
		return nil, err
	}
	out := make([]AssignmentLine, len(rows))
	for i, r := range rows {
		out[i] = AssignmentLine{Progress: r, ClassName: term.Classes[r.Class]}
		if at := slices.IndexFunc(taught, func(t Teaching) bool { return t.ID == r.Teaching }); at >= 0 {
			out[i].Subject, out[i].Staff = taught[at].Subject, taught[at].Staff
			out[i].Mine = taught[at].Staff == me.Staff && me.Staff != (value.ID{})
		}
	}
	return out, nil
}

// AddAssignments gives the same work to each class. A repeated key returns what the first request gave.
func (s *Service) AddAssignments(ctx context.Context, key string, a d.Assignment, classes []value.ID) ([]AssignmentLine, bool, error) {
	me, taught, err := s.writer(ctx, ReadAssignments)
	if err != nil {
		return nil, false, err
	}
	term, err := s.School.Term(ctx, a.Semester)
	if err != nil {
		return nil, false, err
	}
	if a, err = a.Clean(term.First, term.Last); err != nil {
		return nil, false, err
	}
	if err := s.allowed(ctx, a); err != nil {
		return nil, false, err
	}
	rows := make([]d.Assignment, 0, len(classes))
	for _, id := range classes {
		i := slices.IndexFunc(taught, func(t Teaching) bool { return t.ID == id && t.SchoolYear == term.SchoolYear })
		if i < 0 {
			return nil, false, d.ErrClass
		}
		row := a
		row.ID, row.Teaching, row.Class, row.CreatedAt, row.Version = value.NewID(), id, taught[i].Class, me.At, 1
		rows = append(rows, row)
	}
	replay := false
	var given []Progress
	err = s.Store.Within(ctx, true, func(tx Session) error {
		added, err := tx.AddAssignments(ctx, rows, key)
		if err != nil {
			return err
		}
		if given, err = tx.AssignmentsByKey(ctx, classes, key); err != nil {
			return err
		}
		if replay = added == 0; replay {
			if slices.ContainsFunc(given, func(p Progress) bool { return p.Version == 1 && p.Title != a.Title }) {
				return d.ErrKeyReused
			}
			return nil
		}
		if added != len(rows) {
			return d.ErrKeyReused
		}
		return tx.Record(ctx, Change{Action: "learning.assignment.create", Target: "learning.assignment", ID: rows[0].ID, Fields: map[string]any{"classes": len(rows), "dueOn": a.DueOn.String(), "onScreen": a.OnScreen}})
	})
	if err != nil {
		return nil, false, err
	}
	out, err := s.lines(ctx, me, term, given)
	return out, replay, err
}

// allowed refuses work on screen in a unit whose pupils cannot hand it in.
func (s *Service) allowed(ctx context.Context, a d.Assignment) error {
	if !a.OnScreen {
		return nil
	}
	return s.School.OnScreen(ctx)
}

// open finds an assignment the caller may read, with its semester and the pupils of the class when it was due.
func (s *Service) open(ctx context.Context, id value.ID, own bool) (AssignmentSheet, Term, []Pupil, error) {
	var sheet AssignmentSheet
	me, err := s.School.Caller(ctx, ReadAssignments)
	if err != nil {
		return sheet, Term{}, nil, err
	}
	var row d.Assignment
	if err := s.Store.Within(ctx, false, func(tx Session) (e error) {
		row, e = tx.Assignment(ctx, id, false)
		return e
	}); err != nil {
		return sheet, Term{}, nil, err
	}
	term, err := s.School.Term(ctx, row.Semester)
	if err != nil {
		return sheet, term, nil, err
	}
	lines, err := s.lines(ctx, me, term, []Progress{{Assignment: row}})
	if err != nil {
		return sheet, term, nil, err
	}
	sheet.AssignmentLine = lines[0]
	if !sheet.Mine && (own || !me.All) {
		return sheet, term, nil, d.ErrNotFound
	}
	pupils, err := s.School.Pupils(ctx, row.Class, row.DueOn)
	return sheet, term, pupils, err
}

func (sheet *AssignmentSheet) load(ctx context.Context, tx Session, pupils []Pupil) error {
	work, err := tx.Work(ctx, sheet.ID)
	if err != nil {
		return err
	}
	answers := map[value.ID]d.Answer{}
	if sheet.OnScreen {
		if answers, err = tx.Answers(ctx, sheet.ID); err != nil {
			return err
		}
	}
	uses, err := tx.Rubrics().On(ctx, grading.OnAssignment, []value.ID{sheet.ID})
	if err != nil {
		return err
	}
	sheet.Rubric = nil
	if len(uses) == 1 {
		sheet.Rubric = &uses[0]
	}
	sheet.Rows, sheet.HandedIn, sheet.Missing, sheet.Unscored = make([]PupilRow, len(pupils)), 0, 0, 0
	for i, p := range pupils {
		w := work[p.ID]
		w.Student = p.ID
		sheet.Rows[i].Pupil = p
		if sent, ok := answers[p.ID]; ok {
			sheet.Rows[i].Answer = &sent
		}
		w = sheet.Standing(w, sheet.Rows[i].Answer)
		sheet.Rows[i].Work, sheet.Rows[i].Done = w, sheet.Done(w)
		switch w.State {
		case d.HandedIn, d.Late:
			sheet.HandedIn++
			if !sheet.Rows[i].Done {
				sheet.Unscored++
			}
		case d.Missing:
			sheet.Missing++
		}
	}
	return nil
}

// Assignment opens the work of a class.
func (s *Service) Assignment(ctx context.Context, id value.ID) (AssignmentSheet, error) {
	sheet, _, pupils, err := s.open(ctx, id, false)
	if err != nil {
		return sheet, err
	}
	if err := s.Store.Within(ctx, false, func(tx Session) error { return sheet.load(ctx, tx, pupils) }); err != nil {
		return sheet, err
	}
	seen := make([]value.ID, len(pupils))
	for i, p := range pupils {
		seen[i] = p.ID
	}
	return sheet, s.School.Seen(ctx, "getAssignment", "people.student", seen)
}

// write runs one change on the caller's own assignment at the version they read.
func (s *Service) write(ctx context.Context, id value.ID, version int32, fn func(tx Session, sheet *AssignmentSheet, term Term) (Change, error)) (AssignmentSheet, error) {
	sheet, term, pupils, err := s.open(ctx, id, true)
	if err != nil {
		return sheet, err
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		if sheet.Assignment, err = tx.Assignment(ctx, id, true); err != nil {
			return err
		}
		if sheet.Version != version {
			return &d.VersionError{Current: sheet.Version}
		}
		if err := sheet.load(ctx, tx, pupils); err != nil {
			return err
		}
		c, err := fn(tx, &sheet, term)
		if err != nil {
			return err
		}
		c.Target, c.ID = "learning.assignment", id
		if err := tx.Record(ctx, c); err != nil {
			return err
		}
		return sheet.load(ctx, tx, pupils)
	})
	return sheet, err
}

// scored reports whether any pupil has a score here, also one who left the class since.
func scored(ctx context.Context, tx Session, assignment value.ID) (bool, error) {
	work, err := tx.Work(ctx, assignment)
	for _, w := range work {
		if w.Score != nil {
			return true, err
		}
	}
	return false, err
}

// SaveAssignment changes the text and the days. An assignment with scores stays one that is scored.
func (s *Service) SaveAssignment(ctx context.Context, version int32, a d.Assignment) (AssignmentSheet, error) {
	if err := s.allowed(ctx, a); err != nil {
		return AssignmentSheet{}, err
	}
	return s.write(ctx, a.ID, version, func(tx Session, sheet *AssignmentSheet, term Term) (Change, error) {
		next, err := a.Clean(term.First, term.Last)
		if err != nil {
			return Change{}, err
		}
		if sheet.Scored && !next.Scored {
			given, err := scored(ctx, tx, sheet.ID)
			if err != nil {
				return Change{}, err
			}
			if given {
				return Change{}, d.ErrHasWork
			}
		}
		if sheet.OnScreen && !next.OnScreen && slices.ContainsFunc(sheet.Rows, func(r PupilRow) bool { return r.Answer != nil }) {
			return Change{}, d.ErrHasWork
		}
		if !next.Scored && sheet.Rubric != nil {
			if err := tx.Rubrics().Forget(ctx, grading.OnAssignment, []value.ID{sheet.ID}); err != nil {
				return Change{}, err
			}
		}
		now := &sheet.Assignment
		now.Title, now.Topic, now.Instructions, now.GivenOn, now.DueOn, now.Scored, now.OnScreen = next.Title, next.Topic, next.Instructions, next.GivenOn, next.DueOn, next.Scored, next.OnScreen
		return Change{Action: "learning.assignment.update", Fields: map[string]any{"dueOn": now.DueOn.String(), "scored": now.Scored, "onScreen": now.OnScreen}}, tx.SaveAssignment(ctx, now)
	})
}

// DiscardAssignment takes an assignment back until the first pupil's work is recorded or handed in (0041 FR-009).
func (s *Service) DiscardAssignment(ctx context.Context, id value.ID, version int32) error {
	_, err := s.write(ctx, id, version, func(tx Session, sheet *AssignmentSheet, _ Term) (Change, error) {
		if sheet.Recorded || slices.ContainsFunc(sheet.Rows, func(r PupilRow) bool { return r.Answer != nil }) {
			return Change{}, d.ErrHasWork
		}
		if err := tx.Rubrics().Forget(ctx, grading.OnAssignment, []value.ID{id}); err != nil {
			return Change{}, err
		}
		return Change{Action: "learning.assignment.discard"}, tx.RemoveAssignment(ctx, id)
	})
	return err
}

// SetRubric puts a rubric on an assignment before its first score, or takes it off with a zero rubric.
func (s *Service) SetRubric(ctx context.Context, id value.ID, version int32, rubric value.ID) (AssignmentSheet, error) {
	return s.write(ctx, id, version, func(tx Session, sheet *AssignmentSheet, _ Term) (Change, error) {
		if !sheet.Scored {
			return Change{}, d.ErrUnscored
		}
		given, err := scored(ctx, tx, id)
		if err != nil {
			return Change{}, err
		}
		if err := tx.Rubrics().Put(ctx, grading.RubricWork{Kind: grading.OnAssignment, ID: id}, rubric, grading.MostPoints, given); err != nil {
			return Change{}, err
		}
		return Change{Action: "learning.assignment.rubric", Fields: map[string]any{"attached": rubric != (value.ID{})}}, tx.SaveAssignment(ctx, &sheet.Assignment)
	})
}

// SaveWork records who handed in what, and the scores. levels holds the rubric levels picked for the record at the same
// place; the score then follows from them.
func (s *Service) SaveWork(ctx context.Context, id value.ID, version int32, rows []d.Work, levels [][]int32) (AssignmentSheet, error) {
	return s.write(ctx, id, version, func(tx Session, sheet *AssignmentSheet, _ Term) (Change, error) {
		keep := map[value.ID][]int32{}
		for i := range rows {
			var chosen []int32
			if i < len(levels) {
				chosen = levels[i]
			}
			score, kept, err := sheet.Rubric.Judge(rows[i].Student, chosen, rows[i].Score)
			if err != nil {
				return Change{}, err
			}
			rows[i].Score, keep[rows[i].Student] = score, kept
			w := rows[i]
			here := slices.ContainsFunc(sheet.Rows, func(r PupilRow) bool { return r.Pupil.ID == w.Student })
			if !here || slices.ContainsFunc(rows[:i], func(x d.Work) bool { return x.Student == w.Student }) {
				return Change{}, d.ErrNotFound
			}
			if err := sheet.Accept(w); err != nil {
				return Change{}, err
			}
			sheet.Recorded = sheet.Recorded || w.State != ""
		}
		if err := tx.SaveWork(ctx, id, rows); err != nil {
			return Change{}, err
		}
		if sheet.Rubric != nil {
			if err := tx.Rubrics().Keep(ctx, sheet.Rubric.Work, keep); err != nil {
				return Change{}, err
			}
			// A record is what the family reads at once.
			if err := tx.Rubrics().Publish(ctx, grading.OnAssignment, id, grading.RubricPublication{Heading: grading.RubricHeading{Title: sheet.Title}}); err != nil {
				return Change{}, err
			}
		}
		return Change{Action: "learning.assignment.record", Fields: map[string]any{"pupils": len(rows)}}, tx.SaveAssignment(ctx, &sheet.Assignment)
	})
}

// Send puts the scores of a finished class in the grade book, together with the version they were read at. Repeating it
// updates the same assessment, and takes back the score of a pupil who no longer has one.
func (s *Service) Send(ctx context.Context, id value.ID, version int32, kind string, weight int32) (AssignmentSheet, int, error) {
	me, err := s.School.Caller(ctx, ReadAssignments)
	if err != nil {
		return AssignmentSheet{}, 0, err
	}
	taken := 0
	sheet, err := s.write(ctx, id, version, func(tx Session, sheet *AssignmentSheet, _ Term) (Change, error) {
		if !sheet.Scored {
			return Change{}, d.ErrUnscored
		}
		m := Marks{Source: id, Teaching: sheet.Teaching, Semester: sheet.Semester, Title: sheet.Title, Topic: sheet.Topic, Kind: kind, Weight: weight, Scores: map[value.ID]int32{}, Named: true}
		open := 0
		seen := make([]value.ID, len(sheet.Rows))
		for i, r := range sheet.Rows {
			seen[i] = r.Pupil.ID
			if !r.Done {
				open++
			}
			if r.Work.Score != nil {
				m.Scores[r.Pupil.ID] = *r.Work.Score
			} else if sheet.SentAt != nil {
				m.Clear = append(m.Clear, r.Pupil.ID)
			}
		}
		if open > 0 || len(m.Scores) == 0 {
			return Change{}, &d.IncompleteError{Pupils: open}
		}
		if err := s.School.Seen(ctx, "getAssignment", "people.student", seen); err != nil {
			return Change{}, err
		}
		var err error
		if taken, err = tx.Send(ctx, m); err != nil {
			return Change{}, err
		}
		next := sheet.Version + 1
		sheet.SentVersion, sheet.SentAt = &next, &me.At
		return Change{Action: "learning.assignment.send", Fields: map[string]any{"pupils": taken}}, tx.SaveAssignment(ctx, &sheet.Assignment)
	})
	return sheet, taken, err
}
