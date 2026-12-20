//go:build integration

package postgres_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

// Every person below is synthetic: made-up names and numbers.
const (
	nik1  = "3201010101900001"
	nisn1 = "0091234567"
)

// fakes stand in for the org, audit, setting and entitlement contracts the
// store and use cases reach through ports.
type fakes struct {
	mu         sync.Mutex
	foundation value.ID
	audits     []application.AuditEntry
	nisOn      bool
	nis        int
}

func (f *fakes) FoundationOf(context.Context, value.ID) (value.ID, error) { return f.foundation, nil }

func (f *fakes) Record(_ context.Context, tx pgx.Tx, a application.AuditEntry) error {
	if tx == nil {
		return errors.New("audit outside the student transaction")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.audits = append(f.audits, a)
	return nil
}

func (f *fakes) NextNIS(_ context.Context, tx pgx.Tx) (string, bool, error) {
	if tx == nil {
		return "", false, errors.New("numbering outside the student transaction")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.nisOn {
		return "", false, nil
	}
	f.nis++
	return "26" + strconv.Itoa(1000+f.nis), true, nil
}

// Seal is a stand-in sealer: a reversed NIK as ciphertext and a plain
// SHA-256 as digest. The real sealer uses keys held outside the database.
func (f *fakes) Seal(_ context.Context, _ value.ID, nik string) (application.SealedNIK, error) {
	c := []byte(nik)
	for i, j := 0, len(c)-1; i < j; i, j = i+1, j-1 {
		c[i], c[j] = c[j], c[i]
	}
	d := sha256.Sum256([]byte(nik))
	return application.SealedNIK{Ciphertext: c, KeyVersion: 1, Digest: d[:], LastFour: nik[12:]}, nil
}

func (f *fakes) Digest(nik string) ([]byte, error) {
	d := sha256.Sum256([]byte(nik))
	return d[:], nil
}

func (f *fakes) Admit(context.Context, int32, domain.Day) error { return nil }

func (f *fakes) StudentCreated(ctx context.Context, s domain.Student, admission string, at time.Time) (event.Event, error) {
	scope, _ := tenancy.From(ctx)
	return event.New("people.student_created", scope.Unit, at, map[string]any{"studentId": s.ID, "admission": admission})
}

func (f *fakes) StudentStatusChanged(ctx context.Context, s domain.Student, e domain.StatusEntry, entryID value.ID, at time.Time) (event.Event, error) {
	scope, _ := tenancy.From(ctx)
	return event.New("people.student_status_changed", scope.Unit, at, map[string]any{"studentId": s.ID, "entryId": entryID, "to": e.To})
}

// setup migrates a fresh database as `api migrate` does and returns the use
// cases on the application role, the fakes behind them and the owner's pool.
func setup(t *testing.T) (*application.Students, *fakes, *pgxpool.Pool) {
	t.Helper()
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 1}
	if err := fx.New(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), people.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	pc, err := pgxpool.ParseConfig(d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	pc.ConnConfig.RuntimeParams["search_path"] = people.Name
	pool, err := pgxpool.NewWithConfig(t.Context(), pc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	f := &fakes{foundation: value.NewID()}
	clock := value.FixedClock{T: time.Date(2027, 1, 11, 2, 0, 0, 0, time.UTC)}
	store := postgres.NewStudentStore(pool, f, f, f)
	return application.NewStudents(store, f, f, f, clock), f, d.Owner
}

func scope(unit value.ID, write bool) context.Context {
	return tenancy.With(context.Background(), tenancy.Scope{Subject: "operator", Unit: unit, Write: write})
}

func date(t *testing.T, s string) value.Date {
	t.Helper()
	v, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func student(t *testing.T, key, name, birth string) application.CreateStudent {
	t.Helper()
	c := application.CreateStudent{Key: key}
	c.Input.FullName, c.Input.Gender, c.Input.BirthDate = name, "female", date(t, birth)
	c.Input.Admission.Kind = "new"
	return c
}

func ptr[T any](v T) *T { return &v }

// TestStudentLifecycle covers create, replay, the possible-duplicate check,
// the unique NISN, edit with If-Match and a status change against PostgreSQL.
func TestStudentLifecycle(t *testing.T) {
	t.Parallel()
	uc, f, owner := setup(t)
	unit := value.NewID()
	ctx := scope(unit, true)
	f.nisOn = true

	c := student(t, "k1", "Siti  Contoh", "2014-03-02")
	c.Input.NIK, c.Input.NISN, c.Input.Address = nik1, nisn1, "Jl. Contoh 1"
	created, err := uc.Create(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if created.NIK != "************0001" || created.NIS != "261001" || created.Version != 1 || created.Status != domain.StudentActive {
		t.Fatalf("created %+v", created)
	}
	var onlyID bool
	if err := owner.QueryRow(ctx, "SELECT response = to_jsonb($1::uuid) FROM people.idempotency", created.ID).Scan(&onlyID); err != nil || !onlyID {
		t.Error("idempotency must store only the ID")
	}
	got, err := uc.Get(ctx, created.ID)
	if err != nil || got != created {
		t.Fatalf("stored %+v (%v), want %+v", got, err, created)
	}
	if replay, err := uc.Create(ctx, c); err != nil || replay != created {
		t.Fatalf("replayed key: %+v, %v", replay, err)
	}
	other := student(t, "k1", "Siti Contoh", "2014-03-03")
	if _, err := uc.Create(ctx, other); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Errorf("key reused for another student: err = %v", err)
	}

	dup := student(t, "k2", "siti contoh", "2014-03-02")
	var possible *domain.PossibleDuplicateError
	if _, err := uc.Create(ctx, dup); !errors.As(err, &possible) || len(possible.CandidateIDs) != 1 || possible.CandidateIDs[0] != created.ID {
		t.Fatalf("FR-025 possible duplicate: err = %v", err)
	}
	dup.AcknowledgePossibleDuplicate = true
	twin, err := uc.Create(ctx, dup)
	if err != nil || twin.NIS != "261002" {
		t.Fatalf("acknowledged duplicate: %+v, %v", twin, err)
	}
	clash := student(t, "k3", "Rina Contoh", "2013-05-05")
	clash.Input.NISN = nisn1
	if _, err := uc.Create(ctx, clash); !errors.Is(err, domain.ErrDuplicateNISN) {
		t.Errorf("FR-024 taken NISN: err = %v", err)
	}

	if _, err := uc.Edit(ctx, created.ID, domain.StudentPatch{FullName: ptr("Siti Contoh Baru")}, 2); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale If-Match: err = %v", err)
	}
	edited, err := uc.Edit(ctx, created.ID, domain.StudentPatch{FullName: ptr("Siti Contoh Baru"), NIK: ptr("3201010101900002")}, 1)
	if err != nil || edited.Version != 2 || edited.FullName != "Siti Contoh Baru" {
		t.Fatalf("edit: %+v, %v", edited, err)
	}
	if got, _ := uc.Get(ctx, created.ID); got.NIK != "************0002" || got.NameKey != "siti contoh baru" {
		t.Errorf("stored after edit %+v", got)
	}
	if replay, err := uc.Create(ctx, c); err != nil || replay != edited {
		t.Error("replay did not load current student")
	}

	withdrawn, err := uc.Withdraw(ctx, created.ID, date(t, "2027-01-11"), "moved_away", 2)
	if err != nil || withdrawn.Status != domain.StudentWithdrawn || withdrawn.Version != 3 {
		t.Fatalf("withdraw: %+v, %v", withdrawn, err)
	}

	var entries, events int
	if err := owner.QueryRow(t.Context(),
		`SELECT count(*) FROM people.student_status_entry WHERE student_id = $1`, created.ID).Scan(&entries); err != nil || entries != 2 {
		t.Errorf("status entries = %d (%v), want 2", entries, err)
	}
	if err := owner.QueryRow(t.Context(),
		`SELECT count(*) FROM people.outbox WHERE unit_id = $1`, unit).Scan(&events); err != nil || events != 3 {
		t.Errorf("outbox events = %d (%v), want 3", events, err)
	}
	var foundation value.ID
	if err := owner.QueryRow(t.Context(), `SELECT foundation_id FROM people.student WHERE id = $1`, created.ID).Scan(&foundation); err != nil || foundation != f.foundation {
		t.Errorf("foundation_id = %s (%v), want org's %s", foundation, err, f.foundation)
	}
	if len(f.audits) != 4 {
		t.Errorf("audit entries = %d, want 4 (two creates, an edit, a status change)", len(f.audits))
	}
}

// TestNIKNeverStoredPlain proves FR-037 below the use case: neither the
// student row nor the idempotency response holds the plain NIK.
func TestNIKNeverStoredPlain(t *testing.T) {
	t.Parallel()
	uc, _, owner := setup(t)
	ctx := scope(value.NewID(), true)
	c := student(t, "k1", "Dewi Contoh", "2012-08-17")
	c.Input.NIK = nik1
	if _, err := uc.Create(ctx, c); err != nil {
		t.Fatal(err)
	}
	var row, response []byte
	if err := owner.QueryRow(t.Context(),
		`SELECT convert_to(s::text, 'UTF8'), convert_to(i.response::text, 'UTF8') FROM people.student s, people.idempotency i`).
		Scan(&row, &response); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{"student row": row, "idempotency response": response} {
		if bytes.Contains(b, []byte(nik1)) {
			t.Errorf("%s holds the plain NIK", name)
		}
	}
	if bytes.Contains(response, []byte("************0001")) {
		t.Errorf("idempotency response retained the masked NIK")
	}
}

// TestSearchPages walks the name order page by page and matches numbers by prefix (FR-036).
func TestSearchPages(t *testing.T) {
	t.Parallel()
	uc, _, _ := setup(t)
	ctx := scope(value.NewID(), true)
	names := []string{"Ani Contoh", "Budi Contoh", "Citra Contoh", "Dodi Contoh", "Eka Contoh"}
	for i, n := range names {
		c := student(t, "k"+strconv.Itoa(i), n, "2013-01-0"+strconv.Itoa(i+1))
		c.Input.NISN = "00912345" + strconv.Itoa(10+i)
		if _, err := uc.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	var seen []string
	after := ""
	for range 4 {
		page, next, err := uc.List(ctx, "", after, 2)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range page {
			seen = append(seen, s.FullName)
		}
		if next == "" {
			break
		}
		after = next
	}
	if len(seen) != len(names) {
		t.Fatalf("paged %v, want %v", seen, names)
	}
	for i := range names {
		if seen[i] != names[i] {
			t.Fatalf("paged %v, want %v", seen, names)
		}
	}
	if page, _, err := uc.List(ctx, "CONTOH", "", 10); err != nil || len(page) != 5 {
		t.Errorf("name search: %d (%v), want 5", len(page), err)
	}
	if page, _, err := uc.List(ctx, "0091234512", "", 10); err != nil || len(page) != 1 || page[0].FullName != "Citra Contoh" {
		t.Errorf("NISN prefix search: %+v (%v)", page, err)
	}
	var invalid *domain.ValidationError
	if _, _, err := uc.List(ctx, "", "not-a-cursor", 10); !errors.As(err, &invalid) {
		t.Errorf("bad cursor: err = %v", err)
	}
}

// TestConcurrentSameNISN is FR-024's race: of many operators saving the same
// NISN at once, exactly one succeeds.
func TestConcurrentSameNISN(t *testing.T) {
	t.Parallel()
	uc, _, _ := setup(t)
	ctx := scope(value.NewID(), true)
	var (
		wg               sync.WaitGroup
		mu               sync.Mutex
		ok, taken, other int
	)
	for i := range 6 {
		wg.Go(func() {
			c := student(t, "race-"+strconv.Itoa(i), "Murid "+strconv.Itoa(i), "2013-02-0"+strconv.Itoa(i+1))
			c.Input.NISN = nisn1
			_, err := uc.Create(ctx, c)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, domain.ErrDuplicateNISN):
				taken++
			default:
				other++
				t.Errorf("create: %v", err)
			}
		})
	}
	wg.Wait()
	if ok != 1 || taken != 5 || other != 0 {
		t.Fatalf("%d created, %d refused, %d failed; want 1, 5, 0", ok, taken, other)
	}
}

// TestStudentIsolation proves one unit never sees or changes another unit's
// students, and a read-only scope writes nothing.
func TestStudentIsolation(t *testing.T) {
	t.Parallel()
	uc, _, _ := setup(t)
	mine, theirs := value.NewID(), value.NewID()
	s, err := uc.Create(scope(mine, true), student(t, "k1", "Fajar Contoh", "2012-12-12"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uc.Get(scope(theirs, false), s.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("another unit read the student: err = %v", err)
	}
	if page, _, err := uc.List(scope(theirs, false), "", "", 10); err != nil || len(page) != 0 {
		t.Errorf("another unit listed %d students (%v)", len(page), err)
	}
	if _, err := uc.Edit(scope(theirs, true), s.ID, domain.StudentPatch{FullName: ptr("Lain")}, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("another unit edited the student: err = %v", err)
	}
	if _, err := uc.Create(scope(mine, false), student(t, "k2", "Gita Contoh", "2012-11-11")); err == nil {
		t.Error("a read-only scope created a student")
	}
}

func TestGraduateAndSearchIsolation(t *testing.T) {
	uc, _, _ := setup(t)
	unit := value.NewID()
	ctx := scope(unit, true)
	c := student(t, "register", "Synthetic Pupil", "2016-05-12")
	c.Input.NIS = "011122"
	s, err := uc.Create(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"PUPIL", "0111"} {
		for _, tc := range []struct {
			unit value.ID
			want int
		}{{unit, 1}, {value.NewID(), 0}} {
			page, _, err := uc.List(scope(tc.unit, false), q, "", 10)
			if err != nil || len(page) != tc.want {
				t.Fatalf("search count %d: %v", len(page), err)
			}
		}
	}
	on := date(t, "2027-02-01")
	g, err := uc.Graduate(ctx, s.ID, on, s.Version)
	if err != nil || g.Status != "graduated" {
		t.Fatalf("graduate: %v", err)
	}
	if _, err := uc.Withdraw(ctx, s.ID, on, "moved_away", g.Version); !errors.Is(err, domain.ErrStudentNotActive) {
		t.Fatalf("withdraw after graduation: %v", err)
	}
}
