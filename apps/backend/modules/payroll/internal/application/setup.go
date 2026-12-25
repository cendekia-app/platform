package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
)

// terms runs a read or a write of how the school pays.
func (s *Service) terms(ctx context.Context, permission string, write bool, fn func(Person, Terms) error) error {
	me, err := s.School.Caller(ctx, permission)
	if err != nil {
		return err
	}
	return s.Store.Terms(ctx, write, func(tx Terms) error { return fn(me, tx) })
}

// Components lists the pay components, those in use first.
func (s *Service) Components(ctx context.Context) (out []d.Component, err error) {
	err = s.terms(ctx, readSetup, false, func(_ Person, tx Terms) (e error) {
		out, e = tx.Components(ctx)
		return e
	})
	return out, err
}

// AddComponent adds a pay component.
func (s *Service) AddComponent(ctx context.Context, key string, c d.Component) (d.Component, bool, error) {
	c, err := c.Clean()
	if err != nil {
		return c, false, err
	}
	c.ID, c.Version = value.NewID(), 1
	added := false
	err = s.terms(ctx, writeSetup, true, func(me Person, tx Terms) error {
		first, fresh, err := tx.AddComponent(ctx, c, me.Account, key)
		if err != nil {
			return err
		}
		if added = fresh; !fresh {
			if first.Name != c.Name || first.Kind != c.Kind {
				return d.ErrKeyReused
			}
			c = first
			return nil
		}
		return tx.Record(ctx, Change{Action: "payroll.component.create", Target: "payroll.component", ID: c.ID, Fields: map[string]any{"kind": c.Kind}})
	})
	return c, !added, err
}

// SaveComponent renames a component or stops using it. Its kind stays, because slips were calculated with it.
func (s *Service) SaveComponent(ctx context.Context, version int32, next d.Component) (d.Component, error) {
	next, err := next.Clean()
	if err != nil {
		return next, err
	}
	err = s.terms(ctx, writeSetup, true, func(_ Person, tx Terms) error {
		all, err := tx.Components(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(all, func(c d.Component) bool { return c.ID == next.ID })
		if i < 0 {
			return d.ErrNotFound
		}
		if err := atVersion(all[i].Version, version); err != nil {
			return err
		}
		next.Kind, next.Version = all[i].Kind, version+1
		if err := tx.SaveComponent(ctx, next); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "payroll.component.update", Target: "payroll.component", ID: next.ID, Fields: map[string]any{"archived": next.Archived}})
	})
	return next, err
}

// PaidPerson is somebody who works at the school and how they are paid. Setup has version zero until somebody fills it in.
type PaidPerson struct {
	Colleague
	Setup d.Setup
}

// People lists who works at the school today, by name, with how they are paid.
func (s *Service) People(ctx context.Context) ([]PaidPerson, error) {
	me, err := s.School.Caller(ctx, readSetup)
	if err != nil {
		return nil, err
	}
	people, err := s.School.Colleagues(ctx, me.Today, me.Today)
	if err != nil {
		return nil, err
	}
	setups := map[value.ID]d.Setup{}
	err = s.Store.Terms(ctx, false, func(tx Terms) error {
		rows, err := tx.Setups(ctx, value.ID{})
		for _, r := range rows {
			setups[r.Staff] = r
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	out, seen := make([]PaidPerson, len(people)), []value.ID{}
	for i, c := range people {
		out[i] = PaidPerson{c, setups[c.ID]}
		if out[i].Setup.Version > 0 {
			seen = append(seen, c.ID)
		}
	}
	return out, s.School.Seen(ctx, "listPaySetups", "payroll.setup", seen)
}

// colleague returns ErrNotFound for somebody who does not work in the unit today.
func (s *Service) colleague(ctx context.Context, me Person, staff value.ID) (Colleague, error) {
	all, err := s.School.Colleagues(ctx, me.Today, me.Today)
	if err != nil {
		return Colleague{}, err
	}
	i := slices.IndexFunc(all, func(c Colleague) bool { return c.ID == staff })
	if i < 0 {
		return Colleague{}, d.ErrNotFound
	}
	return all[i], nil
}

func setupOf(ctx context.Context, tx Terms, staff value.ID) (d.Setup, error) {
	rows, err := tx.Setups(ctx, staff)
	if err != nil || len(rows) == 0 {
		return d.Setup{Staff: staff}, err
	}
	return rows[0], nil
}

// Person reads how somebody who works here is paid. The read is recorded.
func (s *Service) Person(ctx context.Context, staff value.ID) (PaidPerson, error) {
	me, err := s.School.Caller(ctx, readSetup)
	if err != nil {
		return PaidPerson{}, err
	}
	who, err := s.colleague(ctx, me, staff)
	if err != nil {
		return PaidPerson{}, err
	}
	out := PaidPerson{Colleague: who}
	err = s.Store.Terms(ctx, false, func(tx Terms) (e error) {
		out.Setup, e = setupOf(ctx, tx, staff)
		return e
	})
	if err != nil {
		return PaidPerson{}, err
	}
	return out, s.School.Seen(ctx, "getPaySetup", "payroll.setup", []value.ID{staff})
}

// SaveSetup fills in or changes how one person is paid. Version 1 is a setup nobody filled in yet.
func (s *Service) SaveSetup(ctx context.Context, version int32, next d.Setup) (PaidPerson, error) {
	me, err := s.School.Caller(ctx, writeSetup)
	if err != nil {
		return PaidPerson{}, err
	}
	who, err := s.colleague(ctx, me, next.Staff)
	if err != nil {
		return PaidPerson{}, err
	}
	err = s.Store.Terms(ctx, true, func(tx Terms) error {
		components, err := tx.Components(ctx)
		if err != nil {
			return err
		}
		if next, err = next.Clean(components); err != nil {
			return err
		}
		old, err := setupOf(ctx, tx, next.Staff)
		if err != nil {
			return err
		}
		if err := atVersion(max(old.Version, 1), version); err != nil {
			return err
		}
		next.Version = version + 1
		if err := tx.SaveSetup(ctx, next, me.Account); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "payroll.setup.update", Target: "payroll.setup", ID: next.Staff, Fields: map[string]any{"components": len(next.Amounts)}})
	})
	return PaidPerson{who, next}, err
}

// RateBook is every rate the school pays by, with where it comes from.
type RateBook struct {
	Now      d.Rates // in force today
	National []d.NationalRate
	School   []d.SchoolRates // the latest month first
}

// Rates reads the national rates and those of the school.
func (s *Service) Rates(ctx context.Context) (out RateBook, err error) {
	err = s.terms(ctx, readSetup, false, func(me Person, tx Terms) (e error) {
		out, e = rateBook(ctx, tx, me.Today)
		return e
	})
	return out, err
}

func rateBook(ctx context.Context, tx Terms, today value.Date) (out RateBook, err error) {
	if out.Now, err = tx.Rates(ctx, today); err != nil {
		return out, err
	}
	if out.National, err = tx.NationalRates(ctx); err != nil {
		return out, err
	}
	out.School, err = tx.SchoolRates(ctx)
	return out, err
}

// SaveRates enters or corrects what BPJS and the region set for the school from a month on. Slips that exist keep theirs.
func (s *Service) SaveRates(ctx context.Context, version int32, next d.SchoolRates) (out RateBook, err error) {
	err = s.terms(ctx, writeSetup, true, func(me Person, tx Terms) error {
		national, err := tx.Rates(ctx, next.From)
		if err != nil {
			return err
		}
		if national.Work == nil {
			return d.ErrMonthRange
		}
		if next, err = next.Clean(*national.Work); err != nil {
			return err
		}
		all, err := tx.SchoolRates(ctx)
		if err != nil {
			return err
		}
		current := int32(1)
		if i := slices.IndexFunc(all, func(r d.SchoolRates) bool { return r.From == next.From }); i >= 0 {
			current = all[i].Version
		}
		if err := atVersion(current, version); err != nil {
			return err
		}
		next.Version = version + 1
		if err := tx.SaveSchoolRates(ctx, next, me.Account); err != nil {
			return err
		}
		change := Change{Action: "payroll.rate.update", Target: "payroll.rate", ID: value.NewID(), Fields: map[string]any{"month": next.From.String()}}
		if err := tx.Record(ctx, change); err != nil {
			return err
		}
		out, err = rateBook(ctx, tx, me.Today)
		return err
	})
	return out, err
}
