package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

type (
	// Relative is the guardian or the pupil of a family request. Pupil is false for a guardian.
	Relative struct {
		Account value.ID
		Pupil   bool
		At      time.Time
		Today   value.Date
	}
	ChildPlacement struct {
		d.Placement
		Partner        d.Partner
		SupervisorName string
		Journal        []d.Entry
		Visits         []d.Visit
		Assessment     d.Assessment
		Writable       []value.Date // days the pupil can still write; none for a guardian
	}
	ChildTest struct {
		d.Test
		d.Result
	}
	ChildVacancy struct {
		d.Vacancy
		PartnerName, PartnerAddress string
	}
	// Overview is what a family sees.
	Overview struct {
		Placements []ChildPlacement
		Tests      []ChildTest
		Vacancies  []ChildVacancy
		Today      value.Date
	}
)

// FamilySchool answers what a family's request needs from other modules.
type FamilySchool interface {
	// Open refuses a unit without the flag.
	Open(ctx context.Context) (Relative, error)
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	Seen(ctx context.Context, operation string) error
}

// FamilyStore reads and writes through the family's own database role, for the child of the request.
type FamilyStore interface {
	WithinFamily(ctx context.Context, fn func(FamilySession) error) error
}

type FamilySession interface {
	Recorder
	// ChildPlacements leaves out cancelled ones and holds journal, visits and assessment. Newest first.
	ChildPlacements(ctx context.Context) ([]ChildPlacement, error)
	// ChildTests leaves out cancelled ones.
	ChildTests(ctx context.Context) ([]ChildTest, error)
	// OpenVacancies lists those that take applications on the day.
	OpenVacancies(ctx context.Context, on value.Date) ([]ChildVacancy, error)
	// WriteEntry stores version e.Version over the one before it. It answers ErrJournalClosed when the database refuses.
	WriteEntry(ctx context.Context, placement value.ID, e d.Entry, at time.Time) error
}

// Family serves guardians, and pupils with an account of their own (FR-006, FR-014).
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

func (f *Family) Overview(ctx context.Context) (Overview, error) {
	me, err := f.School.Open(ctx)
	if err != nil {
		return Overview{}, err
	}
	out := Overview{Today: me.Today}
	err = f.Store.WithinFamily(ctx, func(tx FamilySession) (err error) {
		if out.Placements, err = tx.ChildPlacements(ctx); err != nil {
			return err
		}
		if out.Tests, err = tx.ChildTests(ctx); err != nil {
			return err
		}
		out.Vacancies, err = tx.OpenVacancies(ctx, me.Today)
		return err
	})
	if err != nil {
		return out, err
	}
	staff := make([]value.ID, len(out.Placements))
	for i, p := range out.Placements {
		staff[i] = p.Supervisor
	}
	names, err := f.School.StaffNames(ctx, staff)
	if err != nil {
		return out, err
	}
	for i := range out.Placements {
		p := &out.Placements[i]
		p.SupervisorName, p.Writable = names[p.Supervisor], []value.Date{}
		if me.Pupil {
			p.Writable = p.Placement.Writable(p.Journal, me.Today)
		}
	}
	return out, f.School.Seen(ctx, "getChildVocational")
}

// WriteEntry stores what the pupil did on a day over version e.Version (FR-006, BR-002).
func (f *Family) WriteEntry(ctx context.Context, e d.Entry) error {
	me, err := f.School.Open(ctx)
	if err != nil {
		return err
	}
	if !me.Pupil {
		return d.ErrOff
	}
	return f.Store.WithinFamily(ctx, func(tx FamilySession) error {
		placements, err := tx.ChildPlacements(ctx)
		if err != nil {
			return err
		}
		for _, p := range placements {
			if e.Day.Before(p.Starts) || e.Day.After(p.Ends) {
				continue
			}
			var before d.Entry
			for _, old := range p.Journal {
				if old.Day == e.Day {
					before = old
				}
			}
			if e, err = p.Write(before, e, me.Today); err != nil {
				return err
			}
			if err := tx.WriteEntry(ctx, p.ID, e, me.At); err != nil {
				return err
			}
			return tx.Record(ctx, Change{Action: "vocational.journal.update", Target: "vocational.placement", ID: p.ID, Fields: map[string]any{"day": e.Day.String()}})
		}
		return d.ErrJournalClosed
	})
}
