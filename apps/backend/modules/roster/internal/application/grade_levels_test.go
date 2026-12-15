package application_test

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// fakeGrades keeps one unit's grade levels in memory. Write works on a copy
// and keeps it only when fn succeeds, like the transaction it stands for.
type fakeGrades struct {
	mu     sync.Mutex
	grades []domain.GradeLevel
	keys   map[string]gradeKey
	inUse  map[value.ID]bool
}

type gradeKey struct {
	request []byte
	created []domain.GradeLevel
}

func (f *fakeGrades) GradeLevels(_ context.Context, includeArchived bool) ([]domain.GradeLevel, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []domain.GradeLevel
	for _, g := range f.grades {
		if includeArchived || !g.Archived {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b domain.GradeLevel) int { return cmp.Compare(a.Position, b.Position) })
	return out, nil
}

func (f *fakeGrades) Write(_ context.Context, fn func(application.GradeLevelWriter) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	w := &fakeGradeWriter{grades: slices.Clone(f.grades), keys: map[string]gradeKey{}, inUse: f.inUse}
	for k, v := range f.keys {
		w.keys[k] = v
	}
	if err := fn(w); err != nil {
		return err
	}
	f.grades, f.keys = w.grades, w.keys
	return nil
}

type fakeGradeWriter struct {
	grades []domain.GradeLevel
	keys   map[string]gradeKey
	inUse  map[value.ID]bool
}

func (w *fakeGradeWriter) GradeLevels(context.Context) ([]domain.GradeLevel, error) {
	return slices.Clone(w.grades), nil
}

func (w *fakeGradeWriter) Insert(_ context.Context, grades []domain.GradeLevel) error {
	w.grades = append(w.grades, grades...)
	return nil
}

func (w *fakeGradeWriter) Update(_ context.Context, g domain.GradeLevel, previous int32) error {
	for i := range w.grades {
		if w.grades[i].ID == g.ID {
			if w.grades[i].Version != previous {
				return domain.ErrVersionMismatch
			}
			w.grades[i] = g
			return nil
		}
	}
	return domain.ErrGradeLevelNotFound
}

func (w *fakeGradeWriter) InUse(_ context.Context, id value.ID) (bool, error) {
	return w.inUse[id], nil
}

func (w *fakeGradeWriter) Replay(_ context.Context, k string, request []byte) ([]domain.GradeLevel, bool, error) {
	v, ok := w.keys[k]
	switch {
	case !ok:
		return nil, false, nil
	case !bytes.Equal(v.request, request):
		return nil, false, domain.ErrIdempotencyKeyReused
	}
	return slices.Clone(v.created), true, nil
}

func (w *fakeGradeWriter) Remember(_ context.Context, k string, request []byte, grades []domain.GradeLevel) error {
	w.keys[k] = gradeKey{request, slices.Clone(grades)}
	return nil
}

type unitLevel string

func (u unitLevel) Level(context.Context) (string, error) { return string(u), nil }

// failingUnits stands for an organisation lookup that is down.
type failingUnits struct{}

func (failingUnits) Level(context.Context) (string, error) {
	return "", errors.New("unit lookup failed")
}

func gradeSetup(level string) (*application.GradeLevels, *fakeGrades) {
	store := &fakeGrades{keys: map[string]gradeKey{}, inUse: map[value.ID]bool{}}
	return application.NewGradeLevels(store, unitLevel(level)), store
}

func names(grades []domain.GradeLevel) []string {
	out := make([]string, len(grades))
	for i, g := range grades {
		out[i] = g.Name
	}
	return out
}

func strPtr(s string) *string { return &s }

// AC-006: seeding an MTs makes "7", "8", "9"; the same key replays; a new key is refused.
func TestSeedGradeLevelsUseCase(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	uc, _ := gradeSetup("mts")
	seeded, err := uc.Seed(ctx, "k1")
	if err != nil {
		t.Fatal(err)
	}
	if got := names(seeded); !slices.Equal(got, []string{"7", "8", "9"}) {
		t.Fatalf("seeded %v, want 7, 8, 9", got)
	}
	again, err := uc.Seed(ctx, "k1")
	if err != nil || !slices.Equal(again, seeded) {
		t.Errorf("replay: got %v, %v, want the first response", names(again), err)
	}
	if _, err := uc.Seed(ctx, "k2"); !errors.Is(err, domain.ErrGradeLevelsExist) {
		t.Errorf("seed again: err = %v, want ErrGradeLevelsExist", err)
	}
	if _, err := uc.Create(ctx, application.CreateGradeLevel{Key: "k1", Code: "x", Name: "X", Position: 4}); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Errorf("seed key reused for a create: err = %v, want ErrIdempotencyKeyReused", err)
	}
	list, err := uc.List(ctx, false)
	if err != nil || len(list) != 3 {
		t.Errorf("list: got %d, %v, want 3 grade levels", len(list), err)
	}
}

// A retried seed returns the saved result even while the unit lookup fails.
func TestSeedReplayNeedsNoUnitLookup(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	uc, store := gradeSetup("mi")
	seeded, err := uc.Seed(ctx, "k1")
	if err != nil {
		t.Fatal(err)
	}
	down := application.NewGradeLevels(store, failingUnits{})
	again, err := down.Seed(ctx, "k1")
	if err != nil || !slices.Equal(again, seeded) {
		t.Errorf("replay with the unit lookup down: got %v, %v, want the first response", names(again), err)
	}
	_, fresh := gradeSetup("mi")
	if _, err := application.NewGradeLevels(fresh, failingUnits{}).Seed(ctx, "k1"); err == nil {
		t.Error("a new seed needs the unit's level, so it must fail while the lookup is down")
	}
}

func TestCreateGradeLevelUseCase(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	uc, store := gradeSetup("pesantren")
	if _, err := uc.Seed(ctx, "k0"); err == nil {
		t.Fatal("a pesantren has no default grades, seeding must fail")
	}
	c := application.CreateGradeLevel{Key: "k1", Code: "ula", Name: "Ula", Position: 1}
	g, err := uc.Create(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if replay, err := uc.Create(ctx, c); err != nil || replay != g {
		t.Errorf("replay: got %+v, %v, want %+v", replay, err, g)
	}
	c.Name = "Wustha"
	if _, err := uc.Create(ctx, c); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Errorf("same key, other name: err = %v, want ErrIdempotencyKeyReused", err)
	}
	if _, err := uc.Create(ctx, application.CreateGradeLevel{Key: "k2", Code: "ula2", Name: "ULA", Position: 2}); !errors.Is(err, domain.ErrGradeLevelNameTaken) {
		t.Errorf("duplicate name: err = %v, want ErrGradeLevelNameTaken", err)
	}
	if len(store.grades) != 1 {
		t.Errorf("stored %d grade levels, want 1: a refused create must store nothing", len(store.grades))
	}
}

func TestChangeAndArchiveGradeLevel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	uc, store := gradeSetup("mts")
	seeded, err := uc.Seed(ctx, "k1")
	if err != nil {
		t.Fatal(err)
	}
	seven, eight := seeded[0], seeded[1]

	changed, err := uc.Change(ctx, seven.ID, 1, strPtr("VII"), nil)
	if err != nil || changed.Name != "VII" || changed.Version != 2 {
		t.Fatalf("change: got %+v, %v, want VII at version 2", changed, err)
	}
	if _, err := uc.Change(ctx, seven.ID, 1, strPtr("Tujuh"), nil); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale version: err = %v, want ErrVersionMismatch", err)
	}
	if _, err := uc.Change(ctx, value.NewID(), 1, strPtr("X"), nil); !errors.Is(err, domain.ErrGradeLevelNotFound) {
		t.Errorf("unknown grade level: err = %v, want ErrGradeLevelNotFound", err)
	}

	// AC-007: "7A" of the active year uses grade 7.
	store.inUse[seven.ID] = true
	if _, err := uc.Archive(ctx, seven.ID, 2); !errors.Is(err, domain.ErrGradeLevelInUse) {
		t.Errorf("in use: err = %v, want ErrGradeLevelInUse", err)
	}
	archived, err := uc.Archive(ctx, eight.ID, 1)
	if err != nil || !archived.Archived {
		t.Fatalf("archive: got %+v, %v", archived, err)
	}
	if _, err := uc.Archive(ctx, eight.ID, 2); !errors.Is(err, domain.ErrGradeLevelArchived) {
		t.Errorf("archive twice: err = %v, want ErrGradeLevelArchived", err)
	}
	active, _ := uc.List(ctx, false)
	all, _ := uc.List(ctx, true)
	if len(active) != 2 || len(all) != 3 {
		t.Errorf("list: %d active and %d in all, want 2 and 3", len(active), len(all))
	}
}
