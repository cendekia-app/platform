package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

type (
	Tests struct {
		Items []TestRow
		Today value.Date
	}
	// Sitter is a pupil in a test.
	Sitter struct {
		d.Result
		Name string
	}
	TestPage struct {
		Test    d.Test
		Sitters []Sitter
		Today   value.Date
	}
)

func (s *Service) Tests(ctx context.Context) (Tests, error) {
	me, err := s.School.Caller(ctx, ReadCompetency)
	if err != nil {
		return Tests{}, err
	}
	out := Tests{Today: me.Today}
	err = s.Store.Within(ctx, func(tx Session) (err error) {
		out.Items, err = tx.Tests(ctx)
		return err
	})
	return out, err
}

func (s *Service) Test(ctx context.Context, id value.ID) (TestPage, error) {
	me, err := s.School.Caller(ctx, ReadCompetency)
	if err != nil {
		return TestPage{}, err
	}
	out := TestPage{Today: me.Today}
	var results []d.Result
	err = s.Store.Within(ctx, func(tx Session) (err error) {
		if out.Test, err = tx.Test(ctx, id); err != nil {
			return err
		}
		results, err = tx.Results(ctx, id)
		return err
	})
	if err != nil {
		return out, err
	}
	students := make([]value.ID, len(results))
	for i, r := range results {
		students[i] = r.Student
	}
	names, err := s.School.Names(ctx, students)
	if err != nil {
		return out, err
	}
	out.Sitters = make([]Sitter, len(results))
	for i, r := range results {
		out.Sitters[i] = Sitter{Result: r, Name: names[r.Student]}
	}
	return out, s.School.Seen(ctx, "getCompetencyTest", students)
}

// SaveTest plans a test, or changes the one with t.ID at version t.Version while it has no results (FR-011).
func (s *Service) SaveTest(ctx context.Context, t d.Test, students []value.ID) (value.ID, error) {
	if _, err := s.School.Caller(ctx, ManageCompetency); err != nil {
		return t.ID, err
	}
	t, err := t.Clean()
	if err != nil {
		return t.ID, err
	}
	if err := s.active(ctx, students); err != nil {
		return t.ID, err
	}
	action := "vocational.test.update"
	err = s.Store.Within(ctx, func(tx Session) error {
		if t.Version == 0 {
			t.ID, action = value.NewID(), "vocational.test.create"
		} else if _, _, err := openTest(ctx, tx, t.ID); err != nil {
			return err
		}
		t.Version++
		if err := tx.SaveTest(ctx, t); err != nil {
			return err
		}
		if err := tx.Sit(ctx, t.ID, students); err != nil {
			return err
		}
		return tx.Record(ctx, tested(action, t, len(students)))
	})
	return t.ID, err
}

func tested(action string, t d.Test, students int) Change {
	return Change{Action: action, Target: "vocational.test", ID: t.ID, Fields: map[string]any{"on": t.On.String(), "pattern": t.Pattern, "students": students}}
}

// openTest answers a test that may still change.
func openTest(ctx context.Context, tx Session, id value.ID) (d.Test, []d.Result, error) {
	t, err := tx.Test(ctx, id)
	if err != nil {
		return t, nil, err
	}
	results, err := tx.Results(ctx, id)
	if err != nil {
		return t, nil, err
	}
	return t, results, t.Open(results)
}

func (s *Service) CancelTest(ctx context.Context, id value.ID, reason string) error {
	me, err := s.School.Caller(ctx, ManageCompetency)
	if err != nil {
		return err
	}
	if reason, err = said(reason); err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if _, _, err := openTest(ctx, tx, id); err != nil {
			return err
		}
		if err := tx.CancelTest(ctx, id, reason, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "vocational.test.cancel", Target: "vocational.test", ID: id})
	})
}

// SetResults records or corrects the results of everybody over version version of the test (FR-012).
func (s *Service) SetResults(ctx context.Context, id value.ID, version int32, results []d.Result) error {
	me, err := s.School.Caller(ctx, ManageCompetency)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		t, err := tx.Test(ctx, id)
		if err != nil {
			return err
		}
		sitting, err := tx.Results(ctx, id)
		if err != nil {
			return err
		}
		if results, err = t.Judge(sitting, results, me.Today); err != nil {
			return err
		}
		t.Version = version + 1
		if err := tx.SaveTest(ctx, t); err != nil {
			return err
		}
		if err := tx.SaveResults(ctx, id, results, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, tested("vocational.result.update", t, len(results)))
	})
}
