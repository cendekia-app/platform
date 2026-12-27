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
	Clear                      []value.ID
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
		plan.Assessments = rows
		plan, err := plan.Clean()
		if err != nil {
			return Change{}, err
		}
		sheet.Book.Plan = plan
		id := plan.Assessments[at].ID
		var marks []d.Mark
		for _, r := range sheet.Rows {
			score, ok := in.Scores[r.Pupil.ID]
			if !ok {
				old := r.Marks[id]
				if old.Score != nil && slices.Contains(in.Clear, r.Pupil.ID) {
					if old.Remedial != nil {
						return Change{}, &d.FieldError{Field: "body.scores", Message: "Periksa nilai perbaikan di buku nilai sebelum menghapus nilai awal"}
					}
					marks = append(marks, d.Mark{Student: r.Pupil.ID, Assessment: id})
				}
				continue
			}
			m := d.Mark{Student: r.Pupil.ID, Assessment: id, Score: &score, Remedial: r.Marks[id].Remedial}
			if err := m.Check(); err != nil {
				return Change{}, err
			}
			marks = append(marks, m)
			taken++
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
