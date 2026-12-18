package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// SchoolYears holds the school year and semester use cases (FR-001 to FR-005).
type SchoolYears struct {
	store SchoolYearStore
	clock value.Clock
}

// NewSchoolYears returns the school year use cases backed by store.
func NewSchoolYears(store SchoolYearStore, clock value.Clock) *SchoolYears {
	return &SchoolYears{store: store, clock: clock}
}

// CreateSchoolYear is an operator's new school year.
type CreateSchoolYear struct {
	Key       string // Idempotency-Key
	Name      string
	Period    domain.Period
	Semesters []domain.SemesterInput
}

// request is the part of the command that the idempotency key binds.
func (c CreateSchoolYear) request() ([]byte, error) {
	type semester struct {
		Number     int32
		Start, End string
	}
	semesters := make([]semester, len(c.Semesters))
	for i, s := range c.Semesters {
		semesters[i] = semester{s.Number, s.Period.Start.String(), s.Period.End.String()}
	}
	b, err := json.Marshal(struct {
		Name, Start, End string
		Semesters        []semester
	}{c.Name, c.Period.Start.String(), c.Period.End.String(), semesters})
	if err != nil {
		return nil, fmt.Errorf("school year request: %w", err)
	}
	return b, nil
}

// Create records a planned school year with both semesters (FR-001, FR-002).
// Retrying with the same key returns the year exactly as the first request
// returned it, even after the year has since been activated or changed.
func (s *SchoolYears) Create(ctx context.Context, c CreateSchoolYear) (domain.SchoolYear, error) {
	y, err := domain.NewSchoolYear(c.Name, c.Period, c.Semesters)
	if err != nil {
		return domain.SchoolYear{}, err
	}
	req, err := c.request()
	if err != nil {
		return domain.SchoolYear{}, err
	}
	var out domain.SchoolYear
	err = s.store.Write(ctx, func(w SchoolYearWriter) error {
		created, found, err := w.Replay(ctx, c.Key, req)
		if err != nil {
			return err
		}
		if found {
			out = created
			return nil
		}
		years, err := w.Years(ctx)
		if err != nil {
			return err
		}
		if err := domain.CheckNoOverlap(y, years); err != nil {
			return err
		}
		if err := w.Insert(ctx, y); err != nil {
			return err
		}
		out = y
		return w.Remember(ctx, c.Key, req, y)
	})
	if err != nil {
		return domain.SchoolYear{}, fmt.Errorf("create school year: %w", err)
	}
	return out, nil
}

// Get returns one school year of the unit.
func (s *SchoolYears) Get(ctx context.Context, id value.ID) (domain.SchoolYear, error) {
	years, err := s.store.Years(ctx)
	if err != nil {
		return domain.SchoolYear{}, fmt.Errorf("get school year: %w", err)
	}
	return find(years, id)
}

// List returns the unit's school years, newest start first.
func (s *SchoolYears) List(ctx context.Context) ([]domain.SchoolYear, error) {
	years, err := s.store.Years(ctx)
	if err != nil {
		return nil, fmt.Errorf("list school years: %w", err)
	}
	return years, nil
}

// Activate makes a planned year the unit's active year (FR-003).
func (s *SchoolYears) Activate(ctx context.Context, id value.ID, version int32) (domain.SchoolYear, error) {
	return s.update(ctx, id, func(y domain.SchoolYear, years []domain.SchoolYear) (domain.SchoolYear, error) {
		return y.Activate(version, years)
	})
}

// ChangeDates moves a year's start or end (FR-005); nil keeps a date.
func (s *SchoolYears) ChangeDates(ctx context.Context, id value.ID, version int32, start, end *domain.Day) (domain.SchoolYear, error) {
	return s.update(ctx, id, func(y domain.SchoolYear, years []domain.SchoolYear) (domain.SchoolYear, error) {
		changed, err := y.ChangeDates(version, start, end)
		if err != nil {
			return domain.SchoolYear{}, err
		}
		return changed, domain.CheckNoOverlap(changed, years)
	})
}

// update applies change to year id under the unit's lock and stores it.
func (s *SchoolYears) update(ctx context.Context, id value.ID,
	change func(domain.SchoolYear, []domain.SchoolYear) (domain.SchoolYear, error),
) (domain.SchoolYear, error) {
	var out domain.SchoolYear
	err := s.store.Write(ctx, func(w SchoolYearWriter) error {
		years, err := w.Years(ctx)
		if err != nil {
			return err
		}
		y, err := find(years, id)
		if err != nil {
			return err
		}
		changed, err := change(y, years)
		if err != nil {
			return err
		}
		out = changed
		return w.UpdateYear(ctx, changed, y.Version)
	})
	if err != nil {
		return domain.SchoolYear{}, fmt.Errorf("update school year: %w", err)
	}
	return out, nil
}

// ChangeSemesterDates moves one semester's start or end inside its year
// (FR-005); nil keeps a date. It returns the year with the changed semester.
func (s *SchoolYears) ChangeSemesterDates(ctx context.Context, id value.ID, version int32, start, end *domain.Day) (domain.SchoolYear, domain.Semester, error) {
	var (
		year domain.SchoolYear
		sem  domain.Semester
	)
	err := s.store.Write(ctx, func(w SchoolYearWriter) error {
		years, err := w.Years(ctx)
		if err != nil {
			return err
		}
		y, ok := yearOfSemester(years, id)
		if !ok {
			return domain.ErrNotFound
		}
		changed, i, err := y.ChangeSemesterDates(id, version, start, end)
		if err != nil {
			return err
		}
		year, sem = changed, changed.Semesters[i]
		return w.UpdateSemester(ctx, sem, y.Semesters[i].Version)
	})
	if err != nil {
		return domain.SchoolYear{}, domain.Semester{}, fmt.Errorf("update semester: %w", err)
	}
	return year, sem, nil
}

// CurrentSemester returns the active year's semester that contains on, or
// today in Asia/Jakarta when on is nil (FR-004).
func (s *SchoolYears) CurrentSemester(ctx context.Context, on *domain.Day) (domain.SchoolYear, domain.Semester, error) {
	day := domain.DayOf(s.clock.Now())
	if on != nil {
		day = *on
	}
	years, err := s.store.Years(ctx)
	if err != nil {
		return domain.SchoolYear{}, domain.Semester{}, fmt.Errorf("current semester: %w", err)
	}
	return domain.CurrentSemester(years, day)
}

func find(years []domain.SchoolYear, id value.ID) (domain.SchoolYear, error) {
	for _, y := range years {
		if y.ID == id {
			return y, nil
		}
	}
	return domain.SchoolYear{}, domain.ErrNotFound
}

func yearOfSemester(years []domain.SchoolYear, id value.ID) (domain.SchoolYear, bool) {
	for _, y := range years {
		for _, s := range y.Semesters {
			if s.ID == id {
				return y, true
			}
		}
	}
	return domain.SchoolYear{}, false
}
