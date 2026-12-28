package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// anyVersion lets a write that carries its own identity skip the version a person read.
const anyVersion = -2 // the HTTP adapter reads a broken version as -1

// Incoming is one assessment that another module marked. Source names it, so that sending again updates it.
type Incoming struct {
	Source, Teaching, Semester value.ID
	Title, Topic, Kind         string
	Weight                     int32
	Scores                     map[value.ID]int32
	// Clear lists pupils who lost the score they were sent with.
	Clear []value.ID
	// Named says the title and topic belong to the source, so they follow it when it is sent again.
	Named bool
}

// Receive adds the assessment to the caller's own book, or updates the scores of the one it added before, and returns
// how many pupils got a score. The kind and weight the teacher set in the book stay, and so does a remedial score. An excused pupil who has a score now is no longer excused.
func (s *Service) Receive(ctx context.Context, in Incoming) (int, error) {
	taken := 0
	_, err := s.change(ctx, in.Teaching, in.Semester, anyVersion, true, func(tx Session, sheet *Sheet) (Change, error) {
		if sheet.Book.Status != d.Open {
			return Change{}, d.ErrLocked
		}
		if sheet.Teaching.Reporting == Narrative {
			return Change{}, d.ErrNoScores
		}
		plan := sheet.Book.Plan
		rows := slices.Clone(plan.Assessments)
		at := slices.IndexFunc(rows, func(a d.Assessment) bool { return a.Source != nil && *a.Source == in.Source })
		if at < 0 {
			at, rows = len(rows), append(rows, d.Assessment{
				ID: value.NewID(), Source: &in.Source, Title: in.Title, Topic: in.Topic, Kind: in.Kind, Weight: in.Weight,
			})
			if len(rows) > d.MostAssessments {
				return Change{}, d.ErrBookFull
			}
		}
		if in.Named {
			rows[at].Title, rows[at].Topic = in.Title, in.Topic
		}
		plan.Assessments = rows
		plan, err := plan.Clean()
		if err != nil {
			return Change{}, err
		}
		sheet.Book.Plan = plan
		id := plan.Assessments[at].ID
		marks, err := in.marks(id, sheet.Rows)
		if err != nil {
			return Change{}, err
		}
		for _, m := range marks {
			if m.Score != nil {
				taken++
			}
		}
		if err := tx.SaveBook(ctx, &sheet.Book, d.Person{}); err != nil {
			return Change{}, err
		}
		if err := tx.SavePlan(ctx, sheet.Book); err != nil {
			return Change{}, err
		}
		return Change{Action: "grading.gradebook.receive", Fields: map[string]any{"scores": taken, "assessments": len(rows)}}, tx.SaveMarks(ctx, sheet.Book.ID, marks, nil)
	})
	return taken, err
}

// marks turns the scores into marks of assessment id, and empties the mark of a pupil who lost their score. A remedial
// score has to go first, by hand: the book cannot keep it without the score it repairs.
func (in Incoming) marks(id value.ID, rows []Row) ([]d.Mark, error) {
	var out []d.Mark
	for _, r := range rows {
		old := r.Marks[id]
		m := d.Mark{Student: r.Pupil.ID, Assessment: id}
		if score, ok := in.Scores[r.Pupil.ID]; ok {
			m.Score, m.Remedial = &score, old.Remedial
		} else if old.Score == nil || !slices.Contains(in.Clear, r.Pupil.ID) {
			continue
		} else if old.Remedial != nil {
			return nil, &d.FieldError{Field: "body.scores", Message: "Periksa nilai perbaikan di buku nilai sebelum menghapus nilai awal"}
		}
		if err := m.Check(); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
