package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

// Employee is somebody who works at the school, the paper in force and what the office should look at.
type Employee struct {
	Colleague
	Employment d.Employment
	Paper      d.Paper
	Alert      string
}

// Employees lists who works at the school today, by name, also those without a record.
func (s *Service) Employees(ctx context.Context) ([]Employee, error) {
	me, err := s.School.Caller(ctx, readEmployees)
	if err != nil {
		return nil, err
	}
	people, err := s.School.Colleagues(ctx, me.Today)
	if err != nil {
		return nil, err
	}
	records, papers := map[value.ID]d.Employment{}, map[value.ID][]d.Paper{}
	err = s.Store.Files(ctx, false, func(tx Files) error {
		rows, err := tx.Employments(ctx, value.ID{})
		if err != nil {
			return err
		}
		for _, e := range rows {
			records[e.Staff] = e
		}
		all, err := tx.Papers(ctx, value.ID{})
		for _, p := range all {
			papers[p.Staff] = append(papers[p.Staff], p)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make([]Employee, len(people))
	for i, c := range people {
		out[i] = Employee{Colleague: c, Employment: records[c.ID]}
		out[i].Paper, out[i].Alert = d.Standing(papers[c.ID], me.Today)
	}
	return out, nil
}

// EmployeeFile is everything the office keeps about one person.
type EmployeeFile struct {
	Employee
	Papers    []d.Paper // the latest first
	OverLimit bool
}

// Employee opens the file of somebody who works at the school today. The read is recorded.
func (s *Service) Employee(ctx context.Context, staff value.ID) (EmployeeFile, error) {
	me, err := s.School.Caller(ctx, readEmployees)
	if err != nil {
		return EmployeeFile{}, err
	}
	out, err := s.file(ctx, me, staff)
	if err != nil {
		return EmployeeFile{}, err
	}
	return out, s.School.Seen(ctx, "getEmployee", "hr.employment", []value.ID{staff})
}

func (s *Service) file(ctx context.Context, me Person, staff value.ID) (EmployeeFile, error) {
	who, err := s.colleague(ctx, me, staff)
	if err != nil {
		return EmployeeFile{}, err
	}
	out := EmployeeFile{Employee: Employee{Colleague: who, Employment: d.Employment{Staff: staff}}}
	err = s.Store.Files(ctx, false, func(tx Files) error {
		if out.Employment, err = employmentOf(ctx, tx, staff); err != nil {
			return err
		}
		out.Papers, err = tx.Papers(ctx, staff)
		return err
	})
	out.Paper, out.Alert = d.Standing(out.Papers, me.Today)
	out.OverLimit = d.OverLimit(out.Papers)
	return out, err
}

type employments interface {
	Employments(ctx context.Context, staff value.ID) ([]d.Employment, error)
}

// employmentOf is the record of one person, or an empty one at version zero.
func employmentOf(ctx context.Context, tx employments, staff value.ID) (d.Employment, error) {
	rows, err := tx.Employments(ctx, staff)
	if err != nil || len(rows) == 0 {
		return d.Employment{Staff: staff}, err
	}
	return rows[0], nil
}

// change runs one write about a person who works here and answers with their file.
func (s *Service) change(ctx context.Context, staff value.ID, write func(Person, Files) error) (EmployeeFile, error) {
	me, err := s.School.Caller(ctx, writeEmployees)
	if err != nil {
		return EmployeeFile{}, err
	}
	if _, err := s.colleague(ctx, me, staff); err != nil {
		return EmployeeFile{}, err
	}
	err = s.Store.Files(ctx, true, func(tx Files) error {
		if err := tx.Hold(ctx, staff); err != nil {
			return err
		}
		return write(me, tx)
	})
	if err != nil {
		return EmployeeFile{}, err
	}
	return s.file(ctx, me, staff)
}

// SaveEmployment fills in or changes the record of one person. Version 1 is a record nobody filled in yet.
func (s *Service) SaveEmployment(ctx context.Context, version int32, next d.Employment) (EmployeeFile, error) {
	return s.change(ctx, next.Staff, func(me Person, tx Files) error {
		old, err := employmentOf(ctx, tx, next.Staff)
		if err != nil {
			return err
		}
		if err := atVersion(max(old.Version, 1), version); err != nil {
			return err
		}
		next.Version = version + 1
		if err := tx.SaveEmployment(ctx, next, me.Account); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "hr.employment.update", Target: "hr.employment", ID: next.Staff, Fields: map[string]any{"status": next.Status}})
	})
}

// AddPaper records a contract or a decree.
func (s *Service) AddPaper(ctx context.Context, key string, p d.Paper) (EmployeeFile, bool, error) {
	p, err := p.Clean()
	if err != nil {
		return EmployeeFile{}, false, err
	}
	p.ID, p.Version = value.NewID(), 1
	replay := false
	out, err := s.change(ctx, p.Staff, func(me Person, tx Files) error {
		id, added, err := tx.AddPaper(ctx, p, me.Account, key)
		if err != nil {
			return err
		}
		if !added {
			replay = true
			first, err := tx.Paper(ctx, id)
			if err == nil && (first.Staff != p.Staff || first.Kind != p.Kind || first.Number != p.Number || first.StartsOn != p.StartsOn) {
				err = d.ErrKeyReused
			}
			return err
		}
		if err := fits(ctx, tx, p); err != nil {
			return err
		}
		return tx.Record(ctx, paperChange("hr.contract.create", p))
	})
	return out, replay, err
}

func fits(ctx context.Context, tx Files, p d.Paper) error {
	others, err := tx.Papers(ctx, p.Staff)
	if err != nil {
		return err
	}
	return p.Fits(others)
}

func paperChange(action string, p d.Paper) Change {
	fields := map[string]any{"kind": p.Kind, "startsOn": p.StartsOn.String()}
	if last := p.LastDay(); !last.IsZero() {
		fields["endsOn"] = last.String()
	}
	return Change{Action: action, Target: "hr.contract", ID: p.ID, Fields: fields}
}

// editPaper changes a paper that has not been ended.
func (s *Service) editPaper(ctx context.Context, id value.ID, version int32, action string, edit func(d.Paper) (d.Paper, error)) (EmployeeFile, error) {
	var staff value.ID
	// The caller's right comes before the answer whether the paper exists.
	if _, err := s.School.Caller(ctx, writeEmployees); err != nil {
		return EmployeeFile{}, err
	}
	err := s.Store.Files(ctx, false, func(tx Files) error {
		p, err := tx.Paper(ctx, id)
		staff = p.Staff
		return err
	})
	if err != nil {
		return EmployeeFile{}, err
	}
	return s.change(ctx, staff, func(_ Person, tx Files) error {
		old, err := tx.Paper(ctx, id)
		if err != nil {
			return err
		}
		if err := atVersion(old.Version, version); err != nil {
			return err
		}
		next, err := edit(old)
		if err != nil {
			return err
		}
		next.Version = old.Version + 1
		if err := fits(ctx, tx, next); err != nil {
			return err
		}
		if err := tx.SavePaper(ctx, next); err != nil {
			return err
		}
		return tx.Record(ctx, paperChange(action, next))
	})
}

// SavePaper corrects what was typed. Whose paper it is stays.
func (s *Service) SavePaper(ctx context.Context, version int32, next d.Paper) (EmployeeFile, error) {
	return s.editPaper(ctx, next.ID, version, "hr.contract.update", func(old d.Paper) (d.Paper, error) {
		if !old.EndedOn.IsZero() {
			return old, d.ErrPaperEnded
		}
		next.Staff = old.Staff
		return next.Clean()
	})
}

// EndPaper closes a paper before its last day.
func (s *Service) EndPaper(ctx context.Context, id value.ID, version int32, on value.Date, reason string) (EmployeeFile, error) {
	return s.editPaper(ctx, id, version, "hr.contract.end", func(old d.Paper) (d.Paper, error) { return old.End(on, reason) })
}
