package application_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// fakeStore keeps one unit's school years in memory. Write works on a copy and
// keeps it only when fn succeeds, like the transaction it stands for.
type fakeStore struct {
	mu    sync.Mutex
	years []domain.SchoolYear
	keys  map[string]key
}

type key struct {
	request []byte
	created domain.SchoolYear
}

func (f *fakeStore) Years(context.Context) ([]domain.SchoolYear, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.years), nil
}

func (f *fakeStore) Write(_ context.Context, fn func(application.SchoolYearWriter) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	w := &fakeWriter{years: slices.Clone(f.years), keys: map[string]key{}}
	for k, v := range f.keys {
		w.keys[k] = v
	}
	if err := fn(w); err != nil {
		return err
	}
	f.years, f.keys = w.years, w.keys
	return nil
}

type fakeWriter struct {
	years []domain.SchoolYear
	keys  map[string]key
}

func (w *fakeWriter) Years(context.Context) ([]domain.SchoolYear, error) {
	return slices.Clone(w.years), nil
}

func (w *fakeWriter) Insert(_ context.Context, y domain.SchoolYear) error {
	w.years = append(w.years, y)
	return nil
}

func (w *fakeWriter) UpdateYear(_ context.Context, y domain.SchoolYear, previous int32) error {
	for i := range w.years {
		if w.years[i].ID == y.ID {
			if w.years[i].Version != previous {
				return domain.ErrVersionMismatch
			}
			w.years[i].Period, w.years[i].Status, w.years[i].Version = y.Period, y.Status, y.Version
			return nil
		}
	}
	return domain.ErrNotFound
}

func (w *fakeWriter) UpdateSemester(_ context.Context, s domain.Semester, previous int32) error {
	for i := range w.years {
		for j := range w.years[i].Semesters {
			if w.years[i].Semesters[j].ID == s.ID {
				if w.years[i].Semesters[j].Version != previous {
					return domain.ErrVersionMismatch
				}
				w.years[i].Semesters[j] = s
				return nil
			}
		}
	}
	return domain.ErrNotFound
}

func (w *fakeWriter) Replay(_ context.Context, k string, request []byte) (domain.SchoolYear, bool, error) {
	v, ok := w.keys[k]
	switch {
	case !ok:
		return domain.SchoolYear{}, false, nil
	case !bytes.Equal(v.request, request):
		return domain.SchoolYear{}, false, domain.ErrIdempotencyKeyReused
	}
	return v.created, true, nil
}

func (w *fakeWriter) Remember(_ context.Context, k string, request []byte, y domain.SchoolYear) error {
	w.keys[k] = key{request, y}
	return nil
}

func day(t *testing.T, s string) domain.Day {
	t.Helper()
	v, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	d, err := domain.ParseDay(v, "test")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func create(t *testing.T, k, name, start, end, s1, e1, s2, e2 string) application.CreateSchoolYear {
	t.Helper()
	return application.CreateSchoolYear{Key: k, Name: name,
		Period: domain.Period{Start: day(t, start), End: day(t, end)},
		Semesters: []domain.SemesterInput{
			{Number: 1, Period: domain.Period{Start: day(t, s1), End: day(t, e1)}},
			{Number: 2, Period: domain.Period{Start: day(t, s2), End: day(t, e2)}},
		}}
}

func ac001(t *testing.T, k string) application.CreateSchoolYear {
	t.Helper()
	return create(t, k, "2026/2027", "2026-07-01", "2027-06-30", "2026-07-01", "2026-12-31", "2027-01-01", "2027-06-30")
}

func setup() (*application.SchoolYears, *fakeStore) {
	store := &fakeStore{keys: map[string]key{}}
	clock := value.FixedClock{T: time.Date(2027, 1, 10, 18, 0, 0, 0, time.UTC)} // 11 January in Jakarta
	return application.NewSchoolYears(store, clock), store
}

func TestCreateSchoolYear(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	uc, store := setup()

	y, err := uc.Create(ctx, ac001(t, "k1"))
	if err != nil || y.Status != domain.Planned || y.Version != 1 {
		t.Fatalf("AC-001: %+v, %v", y, err)
	}
	again, err := uc.Create(ctx, ac001(t, "k1"))
	if err != nil || again.ID != y.ID || len(store.years) != 1 {
		t.Fatalf("replay: %v, id %s want %s, %d years", err, again.ID, y.ID, len(store.years))
	}
	if _, err := uc.Activate(ctx, y.ID, 1); err != nil {
		t.Fatal(err)
	}
	end := day(t, "2027-06-29")
	if _, _, err := uc.ChangeSemesterDates(ctx, y.Semesters[1].ID, 1, nil, &end); err != nil {
		t.Fatal(err)
	}
	later, err := uc.Create(ctx, ac001(t, "k1"))
	if err != nil || later.Status != domain.Planned || later.Version != 1 || later.Period != y.Period ||
		later.Semesters != y.Semesters {
		t.Errorf("replay after changes must return the first response: %+v, %v", later, err)
	}
	other := create(t, "k1", "2030/2031", "2030-07-01", "2031-06-30", "2030-07-01", "2030-12-31", "2031-01-01", "2031-06-30")
	if _, err := uc.Create(ctx, other); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Errorf("key reused for another year: err = %v", err)
	}
	overlap := create(t, "k2", "2027/2028", "2027-06-01", "2028-06-30", "2027-07-01", "2027-12-31", "2028-01-01", "2028-06-30")
	if _, err := uc.Create(ctx, overlap); !errors.Is(err, domain.ErrSchoolYearOverlap) {
		t.Errorf("AC-002 overlap: err = %v", err)
	}
	if len(store.years) != 1 || len(store.keys) != 1 {
		t.Errorf("a refused create wrote: %d years, %d keys", len(store.years), len(store.keys))
	}
}

func TestActivateAndCurrentSemester(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	uc, _ := setup()
	y, err := uc.Create(ctx, ac001(t, "k1"))
	if err != nil {
		t.Fatal(err)
	}
	next, err := uc.Create(ctx, create(t, "k2", "2027/2028", "2027-07-01", "2028-06-30",
		"2027-07-01", "2027-12-31", "2028-01-01", "2028-06-30"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := uc.CurrentSemester(ctx, nil); !errors.Is(err, domain.ErrNoCurrentSemester) {
		t.Errorf("no active year: err = %v", err)
	}
	active, err := uc.Activate(ctx, y.ID, 1)
	if err != nil || active.Status != domain.Active {
		t.Fatalf("activate: %+v, %v", active, err)
	}
	if _, err := uc.Activate(ctx, next.ID, 1); !errors.Is(err, domain.ErrActiveYearExists) {
		t.Errorf("AC-003: err = %v", err)
	}
	if _, err := uc.Activate(ctx, value.NewID(), 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown year: err = %v", err)
	}
	if _, s, err := uc.CurrentSemester(ctx, nil); err != nil || s.Number != 2 {
		t.Errorf("today (11 January in Jakarta): semester %d, %v", s.Number, err)
	}
	july := day(t, "2027-07-15")
	if _, _, err := uc.CurrentSemester(ctx, &july); !errors.Is(err, domain.ErrNoCurrentSemester) {
		t.Errorf("AC-004 2027-07-15: err = %v", err)
	}
}

func TestChangeDates(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	uc, _ := setup()
	y, err := uc.Create(ctx, ac001(t, "k1"))
	if err != nil {
		t.Fatal(err)
	}
	next, err := uc.Create(ctx, create(t, "k2", "2027/2028", "2027-07-01", "2028-06-30",
		"2027-07-01", "2027-12-31", "2028-01-01", "2028-06-30"))
	if err != nil {
		t.Fatal(err)
	}
	into := day(t, "2027-07-02")
	if _, err := uc.ChangeDates(ctx, y.ID, 1, nil, &into); !errors.Is(err, domain.ErrSchoolYearOverlap) {
		t.Errorf("end inside the next year: err = %v", err)
	}
	earlier := day(t, "2027-06-15")
	if _, err := uc.ChangeDates(ctx, next.ID, 1, &earlier, nil); !errors.Is(err, domain.ErrSchoolYearOverlap) {
		t.Errorf("start inside the previous year: err = %v", err)
	}
	start := day(t, "2027-01-06")
	year, sem, err := uc.ChangeSemesterDates(ctx, y.Semesters[1].ID, 1, &start, nil)
	if err != nil || sem.Period.Start != start || year.Semesters[1].Version != 2 {
		t.Fatalf("move semester 2: %+v, %v", sem, err)
	}
	if _, _, err := uc.ChangeSemesterDates(ctx, y.Semesters[1].ID, 1, &start, nil); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale semester version: err = %v", err)
	}
	got, err := uc.Get(ctx, y.ID)
	if err != nil || got.Semesters[1].Period.Start != start {
		t.Errorf("stored semester 2 start = %s, %v", got.Semesters[1].Period.Start, err)
	}
}
