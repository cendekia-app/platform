package application

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
)

// AnswerRow is one pupil in a sitting.
type AnswerRow struct {
	Pupil  Pupil
	Result d.Result
	Seat   *d.Seat // nil without a start on screen
	Mark   *int32
	Done   bool
}

// AnswerSheet is a class with its paper and every pupil.
type AnswerSheet struct {
	SittingLine
	Paper d.Paper
	Rows  []AnswerRow
	// Rubrics are those on the essay questions of this class, by item.
	Rubrics map[value.ID]grading.RubricUse
}

// AnswerChange clears what is recorded for an item when both the answer and the points are absent.
type AnswerChange struct {
	Item   int // place on the paper, from 1
	Answer *string
	Points *int32
	Levels []int32 // of the rubric on the question; the points follow from them
}

// PupilChange is what a teacher typed for one pupil.
type PupilChange struct {
	Student value.ID
	Absent  bool
	Answers []AnswerChange
}

// PupilAnswers is a change that passed the rules of the paper.
type PupilAnswers struct {
	Student value.ID
	Absent  bool
	Save    []d.Response
	Clear   []value.ID
	// Levels are the rubric levels to keep per item; nil clears them.
	Levels map[value.ID][]int32
}

// lesson finds the caller's own subject in a class, for a day of the semester.
func (s *Service) lesson(ctx context.Context, me Person, teaching, semester value.ID, on value.Date) (Teaching, error) {
	term, err := s.School.Term(ctx, semester)
	if err != nil {
		return Teaching{}, err
	}
	found, err := s.School.Teaching(ctx, TeachingFilter{ID: teaching, Year: term.SchoolYear, Staff: me.Staff})
	if err != nil {
		return Teaching{}, err
	}
	if len(found) != 1 || teaching == (value.ID{}) {
		return Teaching{}, d.ErrClass
	}
	if on.Before(term.First) || term.Last.Before(on) {
		return Teaching{}, &d.FieldError{Field: "body.heldOn", Message: "Tanggal ujian di luar semester ini"}
	}
	return found[0], nil
}

// AddSitting gives a final paper to a class. The same class again returns its sitting.
func (s *Service) AddSitting(ctx context.Context, row d.Sitting) (AnswerSheet, bool, error) {
	me, subjects, err := s.writer(ctx, ReadPapers)
	if err != nil {
		return AnswerSheet{}, false, err
	}
	if err := s.arrange(ctx, &row, ""); err != nil {
		return AnswerSheet{}, false, err
	}
	lesson, err := s.lesson(ctx, me, row.Teaching, row.Semester, row.HeldOn)
	if err != nil {
		return AnswerSheet{}, false, err
	}
	paper, teaching := row.Paper, row.Teaching
	row.ID, row.Class, row.Version = value.NewID(), lesson.Class, 1
	replay := false
	err = s.Store.Within(ctx, true, func(tx Session) error {
		p, err := load(ctx, tx, me, subjects, paper, true)
		if err != nil {
			return err
		}
		if p.Subject != lesson.Subject {
			return d.ErrClass
		}
		if p.Status != d.Final {
			return d.ErrState
		}
		if row.Screen != nil {
			if err := row.Screen.Check(p.Minutes); err != nil {
				return err
			}
		}
		added, err := tx.AddSitting(ctx, row)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "exam.sitting.create", Target: "exam.sitting", ID: row.ID, Fields: arranged(row)})
		}
		replay = true
		rows, err := tx.Sittings(ctx, []value.ID{paper})
		for _, r := range rows {
			if r.Teaching == teaching {
				row = r.Sitting
			}
		}
		return err
	})
	if err != nil {
		return AnswerSheet{}, false, err
	}
	out, err := s.Sitting(ctx, row.ID)
	return out, replay, err
}

// open finds a sitting the caller may read, with the pupils of the class on the day.
func (s *Service) open(ctx context.Context, id value.ID, own bool) (Person, AnswerSheet, []Pupil, error) {
	var sheet AnswerSheet
	me, err := s.School.Caller(ctx, ReadResults)
	if err != nil {
		return me, sheet, nil, err
	}
	var row d.Sitting
	if err := s.Store.Within(ctx, false, func(tx Session) (e error) {
		row, e = tx.Sitting(ctx, id, false)
		return e
	}); err != nil {
		return me, sheet, nil, err
	}
	sheet.Sitting = row
	if me.Staff != (value.ID{}) {
		mine, err := s.School.Teaching(ctx, TeachingFilter{ID: row.Teaching, Staff: me.Staff})
		if err != nil {
			return me, sheet, nil, err
		}
		sheet.Mine = len(mine) == 1
	}
	if !sheet.Mine && (own || !me.All) {
		return me, sheet, nil, d.ErrNotFound
	}
	term, err := s.School.Term(ctx, row.Semester)
	if err != nil {
		return me, sheet, nil, err
	}
	sheet.ClassName = term.Classes[row.Class]
	pupils, err := s.School.Pupils(ctx, row.Class, row.HeldOn)
	return me, sheet, pupils, err
}

func (sheet *AnswerSheet) load(ctx context.Context, tx Session, me Person, pupils []Pupil, lock bool) error {
	// The sitting itself gave access, also to a paper that is no longer shared.
	me.All = true
	paper, err := load(ctx, tx, me, nil, sheet.Sitting.Paper, lock)
	if err != nil {
		return err
	}
	results, seats, err := collect(ctx, tx, paper, sheet.Sitting)
	if err != nil {
		return err
	}
	sheet.Paper, sheet.Started = paper, int32(len(results)) //nolint:gosec // At most the pupils of a class.
	uses, err := tx.Rubrics().On(ctx, grading.OnQuestion, []value.ID{sheet.ID})
	if err != nil {
		return err
	}
	sheet.Rubrics = make(map[value.ID]grading.RubricUse, len(uses))
	for _, u := range uses {
		// A copy of a question that changed or left the paper since no longer applies.
		if slices.ContainsFunc(paper.Items, func(i d.Item) bool {
			return i.ID == u.Part && i.Question.Kind == d.Essay && i.Most() == grading.RubricMost(u.Criteria)
		}) {
			sheet.Rubrics[u.Part] = u
		}
	}
	sheet.Rows = make([]AnswerRow, len(pupils))
	for i, p := range pupils {
		r := results[p.ID]
		r.Student = p.ID
		sheet.Rows[i] = AnswerRow{Pupil: p, Result: r, Mark: paper.Mark(r), Done: paper.Complete(r)}
		if seat, ok := seats[p.ID]; ok {
			sheet.Rows[i].Seat = &seat
		}
	}
	return nil
}

// collect reads what a class answered, on paper and on screen.
func collect(ctx context.Context, tx Session, p d.Paper, s d.Sitting) (map[value.ID]d.Result, map[value.ID]d.Seat, error) {
	results, err := tx.Results(ctx, s.ID)
	if err != nil || s.Screen == nil {
		return results, nil, err
	}
	seats, err := tx.Seats(ctx, s.ID, true)
	for student, seat := range seats {
		results[student] = p.Collect(seat, results[student])
	}
	return results, seats, err
}

func pupilIDs(pupils []Pupil) []value.ID {
	out := make([]value.ID, len(pupils))
	for i, p := range pupils {
		out[i] = p.ID
	}
	return out
}

// Sitting opens the answers of a class.
func (s *Service) Sitting(ctx context.Context, id value.ID) (AnswerSheet, error) {
	me, sheet, pupils, err := s.open(ctx, id, false)
	if err != nil {
		return sheet, err
	}
	if err := s.Store.Within(ctx, false, func(tx Session) error { return sheet.load(ctx, tx, me, pupils, false) }); err != nil {
		return sheet, err
	}
	return sheet, s.School.Seen(ctx, "getExamSitting", "people.student", pupilIDs(pupils))
}

// write runs one change on the caller's own sitting at the version they read.
func (s *Service) write(ctx context.Context, id value.ID, version int32, fn func(tx Session, sheet *AnswerSheet) (Change, error)) (AnswerSheet, error) {
	me, sheet, pupils, err := s.open(ctx, id, true)
	if err != nil {
		return sheet, err
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		if sheet.Sitting, err = tx.Sitting(ctx, id, true); err != nil {
			return err
		}
		if sheet.Version != version {
			return &d.VersionError{Current: sheet.Version}
		}
		// A paper cannot be opened again while answers are being saved.
		if err := sheet.load(ctx, tx, me, pupils, true); err != nil {
			return err
		}
		c, err := fn(tx, &sheet)
		if err != nil {
			return err
		}
		c.Target, c.ID = "exam.sitting", id
		return tx.Record(ctx, c)
	})
	return sheet, err
}

// DiscardSitting takes a paper back from a class without answers.
func (s *Service) DiscardSitting(ctx context.Context, id value.ID, version int32) error {
	_, err := s.write(ctx, id, version, func(tx Session, sheet *AnswerSheet) (Change, error) {
		if sheet.Started > 0 {
			return Change{}, d.ErrHasAnswers
		}
		if err := tx.Rubrics().Forget(ctx, grading.OnQuestion, []value.ID{id}); err != nil {
			return Change{}, err
		}
		return Change{Action: "exam.sitting.discard"}, tx.RemoveSitting(ctx, id)
	})
	return err
}

// SaveAnswers records what a teacher typed and marks what has a key.
func (s *Service) SaveAnswers(ctx context.Context, id value.ID, version int32, changes []PupilChange) (AnswerSheet, error) {
	me, err := s.School.Caller(ctx, ReadResults)
	if err != nil {
		return AnswerSheet{}, err
	}
	return s.write(ctx, id, version, func(tx Session, sheet *AnswerSheet) (Change, error) {
		if sheet.Paper.Status != d.Final {
			return Change{}, d.ErrState
		}
		rows := make([]PupilAnswers, 0, len(changes))
		answers := 0
		for i, c := range changes {
			at := slices.IndexFunc(sheet.Rows, func(r AnswerRow) bool { return r.Pupil.ID == c.Student })
			if at < 0 || slices.ContainsFunc(changes[:i], func(x PupilChange) bool { return x.Student == c.Student }) {
				return Change{}, d.ErrNotFound
			}
			row, err := accept(sheet.Paper, sheet.Rubrics, c)
			if err != nil {
				return Change{}, err
			}
			if seat := sheet.Rows[at].Seat; seat != nil && (!seat.Over || !pointsOnly(sheet.Paper, c)) {
				return Change{}, &d.FieldError{Field: "body.items", Message: "Murid ini mengerjakan di layar. Hanya skor isian dan uraian yang bisa diisi, setelah ia selesai"}
			}
			answers += len(row.Save) + len(row.Clear)
			rows = append(rows, row)
		}
		if err := tx.SaveResults(ctx, id, rows); err != nil {
			return Change{}, err
		}
		if err := keepLevels(ctx, tx, sheet.Rubrics, rows); err != nil {
			return Change{}, err
		}
		if err := tx.SaveSitting(ctx, &sheet.Sitting); err != nil {
			return Change{}, err
		}
		pupils := pupilsOf(sheet.Rows)
		return Change{Action: "exam.sitting.answer", Fields: map[string]any{"pupils": len(rows), "answers": answers}}, sheet.load(ctx, tx, me, pupils, true)
	})
}

// pointsOnly reports whether a change leaves the pupil's own answers alone.
func pointsOnly(p d.Paper, c PupilChange) bool {
	return !c.Absent && !slices.ContainsFunc(c.Answers, func(a AnswerChange) bool { return d.HasKey(p.Items[a.Item-1].Question.Kind) })
}

func accept(p d.Paper, rubrics map[value.ID]grading.RubricUse, c PupilChange) (PupilAnswers, error) {
	out := PupilAnswers{Student: c.Student, Absent: c.Absent, Levels: map[value.ID][]int32{}}
	seen := map[int]bool{}
	for _, a := range c.Answers {
		if a.Item < 1 || a.Item > len(p.Items) || seen[a.Item] {
			return out, d.ErrNotFound
		}
		seen[a.Item] = true
		item := p.Items[a.Item-1]
		if err := judge(rubrics, item.ID, &a, &out); err != nil {
			return out, err
		}
		if a.Answer == nil && a.Points == nil {
			out.Clear = append(out.Clear, item.ID)
			continue
		}
		r, err := response(item, a)
		if err != nil {
			return out, err
		}
		out.Save = append(out.Save, r)
	}
	if c.Absent { // Nothing a pupil who was away has stays, whatever came along.
		for item := range rubrics {
			out.Levels[item] = nil
		}
	}
	return out, nil
}

// judge turns chosen levels into the points of the change and notes which levels to keep.
func judge(rubrics map[value.ID]grading.RubricUse, item value.ID, a *AnswerChange, out *PupilAnswers) error {
	if a.Answer != nil {
		if a.Levels != nil {
			return &d.FieldError{Field: "body.items", Message: "Soal ini tidak memakai rubrik"}
		}
		return nil
	}
	var rubric *grading.RubricUse
	if use, ok := rubrics[item]; ok {
		rubric = &use
	}
	points, levels, err := rubric.Judge(out.Student, a.Levels, a.Points)
	if err != nil {
		return err
	}
	a.Points = points
	if rubric != nil {
		out.Levels[item] = levels
	}
	return nil
}

// response marks an answer that has a key, or takes the points typed for one that has none.
func response(item d.Item, a AnswerChange) (d.Response, error) {
	r := d.Response{Item: item.ID}
	if d.HasKey(item.Question.Kind) {
		if a.Answer == nil || a.Points != nil {
			return r, &d.FieldError{Field: "body.items", Message: "Isi jawaban, bukan skor, untuk soal yang punya kunci"}
		}
		answer, err := item.Question.ReadAnswer(*a.Answer)
		if err != nil {
			return r, err
		}
		r.Answer, r.Points = answer, item.Earn(answer)
		return r, nil
	}
	if a.Points == nil || a.Answer != nil {
		return r, &d.FieldError{Field: "body.items", Message: "Isi skor untuk soal isian dan uraian"}
	}
	if *a.Points < 0 || *a.Points > item.Most() {
		return r, &d.FieldError{Field: "body.items", Message: "Skor melebihi skor soal"}
	}
	r.Points = *a.Points
	return r, nil
}

// keepLevels writes the levels of the pupils that were saved, question by question.
func keepLevels(ctx context.Context, tx Session, rubrics map[value.ID]grading.RubricUse, rows []PupilAnswers) error {
	for item, use := range rubrics {
		keep := map[value.ID][]int32{}
		for _, row := range rows {
			if levels, ok := row.Levels[item]; ok {
				keep[row.Student] = levels
			}
		}
		if err := tx.Rubrics().Keep(ctx, use.Work, keep); err != nil {
			return err
		}
	}
	return nil
}

// SetRubric puts a rubric on an essay question for this class before its first points, or takes it off with a zero
// rubric.
func (s *Service) SetRubric(ctx context.Context, id value.ID, version int32, number int, rubric value.ID) (AnswerSheet, error) {
	me, err := s.School.Caller(ctx, ReadResults)
	if err != nil {
		return AnswerSheet{}, err
	}
	return s.write(ctx, id, version, func(tx Session, sheet *AnswerSheet) (Change, error) {
		if sheet.Paper.Status != d.Final {
			return Change{}, d.ErrState
		}
		if number < 1 || number > len(sheet.Paper.Items) {
			return Change{}, d.ErrNotFound
		}
		item := sheet.Paper.Items[number-1]
		if item.Question.Kind != d.Essay {
			return Change{}, &d.FieldError{Field: "path.number", Message: "Rubrik hanya untuk soal uraian"}
		}
		// Only points a teacher recorded count: a blank answer on screen earns 0 by itself.
		given, err := tx.Results(ctx, id)
		if err != nil {
			return Change{}, err
		}
		scored := false
		for _, r := range given {
			_, ok := r.Responses[item.ID]
			scored = scored || ok
		}
		work := grading.RubricWork{Kind: grading.OnQuestion, ID: id, Part: item.ID}
		if err := tx.Rubrics().Put(ctx, work, rubric, item.Most(), scored); err != nil {
			return Change{}, err
		}
		if err := tx.SaveSitting(ctx, &sheet.Sitting); err != nil {
			return Change{}, err
		}
		return Change{Action: "exam.sitting.rubric", Fields: map[string]any{"attached": rubric != (value.ID{})}}, sheet.load(ctx, tx, me, pupilsOf(sheet.Rows), true)
	})
}

func pupilsOf(rows []AnswerRow) []Pupil {
	out := make([]Pupil, len(rows))
	for i, r := range rows {
		out[i] = r.Pupil
	}
	return out
}

// Send puts the marks of a complete class in the grade book. Repeating it updates the same assessment.
func (s *Service) Send(ctx context.Context, id value.ID, version int32, m Marks) (AnswerSheet, int, error) {
	m.Title, m.Topic = strings.TrimSpace(m.Title), strings.TrimSpace(m.Topic)
	me, err := s.School.Caller(ctx, ReadResults)
	if err != nil {
		return AnswerSheet{}, 0, err
	}
	var taken int
	sheet, err := s.write(ctx, id, version, func(tx Session, sheet *AnswerSheet) (Change, error) {
		missing := 0
		m.Source, m.Teaching, m.Semester, m.Scores = id, sheet.Teaching, sheet.Semester, map[value.ID]int32{}
		seen := make([]value.ID, 0, len(sheet.Rows))
		for _, r := range sheet.Rows {
			seen = append(seen, r.Pupil.ID)
			if !r.Done {
				missing++
			}
			if r.Mark != nil {
				m.Scores[r.Pupil.ID] = *r.Mark
			} else if sheet.SentAt != nil {
				m.Clear = append(m.Clear, r.Pupil.ID)
			}
		}
		if missing > 0 || len(m.Scores) == 0 {
			return Change{}, &d.IncompleteError{Pupils: missing}
		}
		if err := s.School.Seen(ctx, "getExamSitting", "people.student", seen); err != nil {
			return Change{}, err
		}
		var err error
		taken, err = tx.Send(ctx, m)
		if err != nil {
			return Change{}, err
		}
		next := sheet.Version + 1
		sheet.SentVersion, sheet.SentAt = &next, &me.At
		if sheet.Screen != nil {
			if err := tx.SaveMarks(ctx, id, m.Scores); err != nil {
				return Change{}, err
			}
		}
		// The essay levels reach a family with the marks, not before.
		if len(sheet.Rubrics) > 0 {
			labels := make(map[value.ID]string, len(sheet.Paper.Items))
			for i, item := range sheet.Paper.Items {
				labels[item.ID] = "Soal " + strconv.Itoa(i+1)
			}
			p := grading.RubricPublication{Heading: grading.RubricHeading{Title: sheet.Paper.Title}, Labels: labels, Pupils: seen}
			if err := tx.Rubrics().Publish(ctx, grading.OnQuestion, id, p); err != nil {
				return Change{}, err
			}
		}
		return Change{Action: "exam.sitting.send", Fields: map[string]any{"pupils": taken}}, tx.SaveSitting(ctx, &sheet.Sitting)
	})
	return sheet, taken, err
}

// Facts is the analysis of a paper over the classes the caller chose from what they may read.
type Facts struct {
	Paper   d.Paper
	Classes int
	d.Analysis
}

// Analyse looks at one sitting, or at every sitting of the paper the caller may read.
func (s *Service) Analyse(ctx context.Context, paper, sitting value.ID) (Facts, error) {
	me, subjects, err := s.reader(ctx, ReadResults)
	if err != nil {
		return Facts{}, err
	}
	var out Facts
	var seen []value.ID
	err = s.Store.Within(ctx, false, func(tx Session) error {
		p, err := load(ctx, tx, me, subjects, paper, false)
		if err != nil {
			return err
		}
		sheet, err := s.sheet(ctx, tx, me, p)
		if err != nil {
			return err
		}
		var results []d.Result
		for _, line := range sheet.Sittings {
			if sitting != (value.ID{}) && line.ID != sitting {
				continue
			}
			rows, _, err := collect(ctx, tx, p, line.Sitting)
			if err != nil {
				return err
			}
			out.Classes++
			for student, r := range rows {
				results, seen = append(results, r), append(seen, student)
			}
		}
		if sitting != (value.ID{}) && out.Classes == 0 {
			return d.ErrNotFound
		}
		out.Paper, out.Analysis = p, p.Analyse(results)
		return nil
	})
	if err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "getExamAnalysis", "people.student", seen)
}
