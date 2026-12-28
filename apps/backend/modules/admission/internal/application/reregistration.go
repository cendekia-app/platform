package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// countOpen notes for every child with a seat what is still missing. The answers are only counted, so no read of them is recorded.
func (s *Service) countOpen(ctx context.Context, q Session, i d.Intake, rows []d.Application) error {
	var owners []d.Owner
	var seated []value.ID
	for _, a := range rows {
		if a.Status == d.Accepted {
			owners, seated = append(owners, a.Owner()), append(seated, a.ID)
		}
	}
	if len(seated) == 0 {
		return nil
	}
	answers, err := q.AnswersOf(ctx, owners)
	if err != nil {
		return err
	}
	agreed, err := q.Agreements(ctx, seated)
	if err != nil {
		return err
	}
	sections := s.Sections(i)
	for n := range rows {
		if a := &rows[n]; a.Status == d.Accepted {
			a.Agreed = agreed[a.ID]
			a.CountOpen(i, sections, answers[a.Owner().Record()])
		}
	}
	return nil
}

func (s *Service) withOpen(ctx context.Context, q Session, i d.Intake, a d.Application) (d.Application, error) {
	rows := []d.Application{a}
	err := s.countOpen(ctx, q, i, rows)
	return rows[0], err
}

// Desk is what the office notes when a family with a seat comes to the counter.
type Desk struct {
	Papers     []string // of those asked at re-registration, the ones the office saw
	Statements []int32
	AgreedBy   string // who agreed to them
}

// ReRegister notes the later papers and the statements of a child with a seat (0059/FR-012). An agreement stays once it is given.
func (s *Service) ReRegister(ctx context.Context, id value.ID, version int32, in Desk) (d.Application, d.Intake, error) {
	return s.edit(ctx, id, version, func(q Session, i d.Intake, a *d.Application, by d.Person) error {
		if err := a.ReRegisters(); err != nil {
			return err
		}
		if slices.ContainsFunc(in.Papers, func(p string) bool { return !slices.Contains(i.LaterDocuments, p) }) {
			return &d.FieldError{Field: "body.documentsSeen", Message: "Gelombang ini tidak meminta dokumen itu"}
		}
		before := slices.DeleteFunc(slices.Clone(a.Seen), func(p string) bool { return slices.Contains(i.LaterDocuments, p) })
		a.Seen = d.Unique(append(before, in.Papers...))
		var name string
		if len(in.Statements) > 0 {
			var err error
			if name, err = d.Agreer(in.AgreedBy); err != nil {
				return err
			}
		}
		rows, err := a.Agree(i.Form, in.Statements, name, by)
		if err != nil {
			return err
		}
		if err := q.SaveApplication(ctx, *a); err != nil {
			return err
		}
		if err := q.Agree(ctx, a.ID, rows); err != nil {
			return err
		}
		c := applicationChange("admission.application.review", *a, "")
		c.Fields["statements"] = len(rows)
		return q.Record(ctx, c)
	})
}

// open is what the family may write now: the form until the office takes it in, and the later part once the child has the seat.
func (f *Families) open(o Own) ([]d.Section, error) {
	if o.seated() {
		return f.AskedLater(o), nil
	}
	return f.Asked(o), o.Submission.Undecided()
}

func (o Own) seated() bool { return o.Application != nil && o.Application.ReRegisters() == nil }

// AskedLater is what the family fills in once it has the seat.
func (f *Families) AskedLater(o Own) []d.Section {
	return d.AtReRegistration(f.Office.Sections(o.Intake))
}

// openPaper refuses a photo of a paper the family does not hand in now.
func openPaper(o Own, document string) error {
	papers := o.Intake.LaterDocuments
	if !o.seated() {
		if err := o.Submission.Undecided(); err != nil {
			return err
		}
		papers = o.Intake.Documents
	}
	if !slices.Contains(papers, document) {
		return &d.FieldError{Field: "path.document", Message: "Gelombang ini tidak meminta dokumen itu"}
	}
	return nil
}

// AgreeTo keeps the statements a family agrees to online (0059/FR-012).
func (f *Families) AgreeTo(ctx context.Context, code string, numbers []int32) (Own, error) {
	return f.change(ctx, code, func(o *Own, w OwnWork) error {
		if !o.seated() {
			return d.ErrState
		}
		rows, err := o.Application.Agree(o.Intake.Form, numbers, o.Submission.Guardian.Name, d.Person{At: f.Office.Clock.Now()})
		if err != nil {
			return err
		}
		return w.Agree(ctx, o.Application.ID, rows)
	})
}
