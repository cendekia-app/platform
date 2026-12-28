package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

type noon struct{}

func (noon) Now() time.Time { return time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC) }

type keyring struct {
	keys  map[d.Digest]d.Key
	fail  error
	calls []d.Call
}

func (r *keyring) Find(_ context.Context, digest d.Digest) (d.Key, error) {
	if r.fail != nil {
		return d.Key{}, r.fail
	}
	k, ok := r.keys[digest]
	if !ok {
		return k, d.ErrNotFound
	}
	return k, nil
}

func (r *keyring) Used(_ context.Context, _ d.Key, c d.Call, _ value.Date) error {
	r.calls = append(r.calls, c)
	return nil
}

// closed is a school nobody may read.
type closed struct{ t *testing.T }

func (c closed) hit() error                                          { c.t.Error("a school was read"); return d.ErrUnavailable }
func (c closed) School(context.Context) (d.School, error)            { return d.School{}, c.hit() }
func (c closed) ClassGroups(context.Context) ([]d.ClassGroup, error) { return nil, c.hit() }
func (c closed) SchoolDays(context.Context, d.Period) (d.SchoolDays, error) {
	return d.SchoolDays{}, c.hit()
}
func (c closed) Students(context.Context, value.ID) ([]d.Student, error) { return nil, c.hit() }
func (c closed) Absences(context.Context, value.ID, d.Period) ([]d.Absence, error) {
	return nil, c.hit()
}

func (r *keyring) add(t *testing.T, change func(*d.Key)) string {
	t.Helper()
	today := value.DayOf(noon{}.Now())
	k, secret, err := d.NewKey(d.Key{ID: value.NewID(), Unit: value.NewID(), Receiver: "a", Purpose: "b", Data: []d.Data{d.Classes}, ExpiresOn: today.AddDays(30), Asked: d.Step{Account: value.NewID()}}, today)
	if err != nil {
		t.Fatal(err)
	}
	k.Approved = &d.Step{Account: value.NewID()}
	if change != nil {
		change(&k)
	}
	r.keys[k.Digest] = k
	return secret
}

// AC-002: whatever is wrong with a key, the answer is the same.
func TestAdmitAnswersOneErrorForEveryWrongKey(t *testing.T) {
	t.Parallel()
	ring := &keyring{keys: map[d.Digest]d.Key{}}
	on := &school{}
	r := a.Reader{Keys: ring, Switch: on, Live: closed{t}, Sample: a.Sample{}, Clock: noon{}}
	good := ring.add(t, nil)
	if _, err := r.Admit(t.Context(), good); err != nil {
		t.Fatalf("a good key: %v", err)
	}
	wrong := map[string]string{
		"none": "", "not a key": "abc", "unknown": good[:len(good)-1] + "_",
		"waiting": ring.add(t, func(k *d.Key) { k.Approved = nil }),
		"ended":   ring.add(t, func(k *d.Key) { k.Ended = &d.Step{} }),
		"expired": ring.add(t, func(k *d.Key) { k.ExpiresOn = value.DayOf(noon{}.Now()).AddDays(-1) }),
	}
	for name, token := range wrong {
		if _, err := r.Admit(t.Context(), token); err != d.ErrInvalidKey { //nolint:errorlint // exactly this error, without a hint
			t.Errorf("%s: %v", name, err)
		}
	}
	on.off.Store(true)
	if _, err := r.Admit(t.Context(), good); err != d.ErrInvalidKey { //nolint:errorlint // exactly this error, without a hint
		t.Errorf("an off school: %v", err)
	}
	ring.fail = errors.New("no database")
	if _, err := r.Admit(t.Context(), good); err == nil || errors.Is(err, d.ErrInvalidKey) {
		t.Errorf("our own fault reads as a wrong key: %v", err)
	}
}

// AC-005: a test key reads the sample, and is not in the log of the school.
func TestATestKeyReadsTheSample(t *testing.T) {
	t.Parallel()
	ring := &keyring{keys: map[d.Digest]d.Key{}}
	r := a.Reader{Keys: ring, Switch: &school{}, Live: closed{t}, Sample: a.Sample{}, Clock: noon{}}
	key, err := r.Admit(t.Context(), ring.add(t, func(k *d.Key) {
		k.Test, k.Approved, k.Data = true, nil, []d.Data{d.Classes, d.Students, d.Attendance}
	}))
	if err != nil {
		t.Fatal(err)
	}
	classes, err := a.Read(t.Context(), &r, key, d.Classes, func(ctx context.Context, rec a.Records) ([]d.ClassGroup, error) { return rec.ClassGroups(ctx) })
	if err != nil || len(classes) == 0 {
		t.Fatalf("classes %v, %v", classes, err)
	}
	for _, c := range classes {
		pupils, err := a.Read(t.Context(), &r, key, d.Students, func(ctx context.Context, rec a.Records) ([]d.Student, error) { return rec.Students(ctx, c.ID) })
		if err != nil || len(pupils) == 0 {
			t.Errorf("%s: %v, %v", c.Name, pupils, err)
		}
	}
	week := d.Period{From: value.DayOf(noon{}.Now()), To: value.DayOf(noon{}.Now()).AddDays(6)}
	days, err := a.Read(t.Context(), &r, key, d.Classes, func(ctx context.Context, rec a.Records) (d.SchoolDays, error) { return rec.SchoolDays(ctx, week) })
	if err != nil || len(days.Days) != 5 {
		t.Errorf("a week has %v, %v", days, err)
	}
	if err := r.Log(t.Context(), key, "readOpenSchool", 200, noon{}.Now()); err != nil || len(ring.calls) != 0 {
		t.Errorf("logged %v, %v", ring.calls, err)
	}
}

// AC-004: a key opens only what it was given for.
func TestReadRefusesDataTheKeyLacks(t *testing.T) {
	t.Parallel()
	ring := &keyring{keys: map[d.Digest]d.Key{}}
	r := a.Reader{Keys: ring, Switch: &school{}, Live: closed{t}, Sample: a.Sample{}, Clock: noon{}}
	key, err := r.Admit(t.Context(), ring.add(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.Read(t.Context(), &r, key, d.Students, func(ctx context.Context, rec a.Records) ([]d.Student, error) { return rec.Students(ctx, value.NewID()) })
	if !errors.Is(err, d.ErrLacksData) {
		t.Errorf("students without the right: %v", err)
	}
	if err := r.Log(t.Context(), key, "listOpenStudents", 403, noon{}.Now()); err != nil || len(ring.calls) != 1 || ring.calls[0].Status != 403 {
		t.Errorf("logged %v, %v", ring.calls, err)
	}
}
