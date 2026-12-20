package application

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// All people and numbers below are synthetic.

var monday = time.Date(2027, 1, 11, 2, 0, 0, 0, time.UTC) // 09:00 in Jakarta

func setup() (*Students, *memory, *quota) {
	m, q := newMemory(), &quota{cap: 1000}
	return NewStudents(m, fakeSealer{}, q, events{}, value.FixedClock{T: monday}), m, q
}

func ahmad(key string) CreateStudent {
	c := CreateStudent{Key: key}
	c.Input = domain.StudentInput{FullName: "Ahmad Fauzi", Gender: "male", BirthDate: wire("2016-05-12"), NISN: "0161234567", NIK: "3201010101010001"}
	c.Input.Admission.Kind = "new"
	return c
}

func siti(key string) CreateStudent {
	c := CreateStudent{Key: key}
	c.Input = domain.StudentInput{FullName: "Siti Aminah", Gender: "female", BirthDate: wire("2017-02-03")}
	c.Input.Admission.Kind = "new"
	return c
}

func TestCreateStudent(t *testing.T) {
	ctx := context.Background()
	u, m, _ := setup()

	// AC-021: active, a registered entry, one people.student_created.
	s, err := u.Create(ctx, ahmad("k1"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Status != domain.StudentActive || s.Version != 1 || s.StatusSince.String() != "2027-01-11" {
		t.Errorf("student = %+v", s)
	}
	if s.NIK != "************0001" {
		t.Errorf("create response NIK = %q, want it masked", s.NIK)
	}
	if got := m.data.entries[s.ID]; len(got) != 1 || got[0].Event != domain.EventRegistered {
		t.Errorf("entries = %+v", got)
	}
	if len(m.data.events) != 1 || m.data.events[0].Name != "people.student_created" || payload(m.data.events[0])["studentId"] != s.ID.String() {
		t.Errorf("events = %+v", m.data.events)
	}
	if nik := m.data.niks[s.ID]; nik == nil || nik.LastFour != "0001" {
		t.Errorf("stored NIK = %+v", nik)
	}
	// FR-058: the audit entry has the NIK masked.
	a := m.data.audit[0]
	if a.Permission != PermStudentCreate || !slices.Contains(a.Changes, domain.Change{Field: "nik", New: "************0001"}) {
		t.Errorf("audit = %+v", a)
	}

	// The same key and request return the first student; a different request is refused.
	again, err := u.Create(ctx, ahmad("k1"))
	if err != nil || again.ID != s.ID || len(m.data.students) != 1 {
		t.Errorf("retry: %+v, %v", again, err)
	}
	// A retry after a change returns the current student.
	addr := "Jl. Kenanga 2"
	if _, err := u.Edit(ctx, s.ID, domain.StudentPatch{Address: &addr}, 1); err != nil {
		t.Fatal(err)
	}
	if later, err := u.Create(ctx, ahmad("k1")); err != nil || later.ID != s.ID || later.Version != 2 || later.Address != addr {
		t.Errorf("retry after an edit: %+v, %v", later, err)
	}
	other := ahmad("k1")
	other.Input.Address = "Jl. Melati 1"
	if _, err := u.Create(ctx, other); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Errorf("reused key: err = %v", err)
	}
	// The key binds a SHA-256 fingerprint, never the request with its NIK.
	if got := len(m.data.keys["k1"].request); got != 32 {
		t.Errorf("idempotency request is %d bytes, want a 32-byte hash", got)
	}

	// AC-023: duplicate NISN and NIS.
	dup := ahmad("k2")
	dup.Input.FullName, dup.Input.NIK = "Budi Santoso", ""
	if _, err := u.Create(ctx, dup); !errors.Is(err, domain.ErrDuplicateNISN) {
		t.Errorf("duplicate NISN: err = %v", err)
	}
	if len(m.data.students) != 1 || len(m.data.events) != 1 {
		t.Error("a refused create left rows or events behind")
	}
}

func TestPossibleDuplicate(t *testing.T) {
	ctx := context.Background()
	u, m, _ := setup()
	first, err := u.Create(ctx, siti("k1"))
	if err != nil {
		t.Fatal(err)
	}
	// AC-024: same normalized name and birth date needs acknowledgement.
	c := siti("k2")
	c.Input.FullName = "siti  aminah"
	_, err = u.Create(ctx, c)
	if ids, ok := IsPossibleDuplicate(err); !ok || !slices.Equal(ids, []value.ID{first.ID}) {
		t.Fatalf("err = %v", err)
	}
	c.AcknowledgePossibleDuplicate = true
	if _, err := u.Create(ctx, c); err != nil || len(m.data.students) != 2 {
		t.Errorf("acknowledged: err = %v, %d students", err, len(m.data.students))
	}
}

func TestAutoNIS(t *testing.T) {
	ctx := context.Background()
	u, m, _ := setup()
	if s, err := u.Create(ctx, siti("k1")); err != nil || s.NIS != "" {
		t.Errorf("setting off: NIS %q, %v", s.NIS, err)
	}
	// AC-025: the next number of the series when the setting is on.
	m.nisOn, m.nextNIS = true, 41
	c := ahmad("k2")
	s, err := u.Create(ctx, c)
	if err != nil || s.NIS != "2027-0042" {
		t.Errorf("setting on: NIS %q, %v", s.NIS, err)
	}
	// A given NIS is kept.
	c = siti("k3")
	c.Input.FullName, c.Input.NIS = "Rina Wulandari", "2026/015"
	if s, err := u.Create(ctx, c); err != nil || s.NIS != "2026/015" {
		t.Errorf("given NIS: %q, %v", s.NIS, err)
	}
}

func TestStudentQuota(t *testing.T) {
	ctx := context.Background()
	u, m, q := setup()
	q.active = 1000
	// AC-026: nothing is written past the cap.
	if _, err := u.Create(ctx, ahmad("k1")); !errors.Is(err, domain.ErrStudentQuotaExceeded) {
		t.Errorf("err = %v", err)
	}
	if len(m.data.students) != 0 || len(m.data.events) != 0 || len(m.data.audit) != 0 {
		t.Error("a refused create left rows behind")
	}
}

func TestEditStudent(t *testing.T) {
	ctx := context.Background()
	u, m, _ := setup()
	s, err := u.Create(ctx, ahmad("k1"))
	if err != nil {
		t.Fatal(err)
	}
	addr, nik := "Jl. Kenanga 2", "3201010101010002"
	// AC-027 and AC-028: the first save wins, its audit has the NIK masked.
	edited, err := u.Edit(ctx, s.ID, domain.StudentPatch{Address: &addr, NIK: &nik}, 1)
	if err != nil || edited.Version != 2 {
		t.Fatalf("edit: %+v, %v", edited, err)
	}
	if got := m.data.niks[s.ID]; got == nil || got.LastFour != "0002" {
		t.Errorf("stored NIK = %+v", got)
	}
	a := m.data.audit[len(m.data.audit)-1]
	if a.Permission != PermStudentUpdate || !slices.Contains(a.Changes, domain.Change{Field: "nik", Old: "************0001", New: "************0002"}) {
		t.Errorf("audit = %+v", a)
	}
	if _, err := u.Edit(ctx, s.ID, domain.StudentPatch{Address: &addr}, 1); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale edit: err = %v", err)
	}
	// Resubmitting the stored NIK is no change; a new NIK with the same last
	// four digits is one.
	if same, err := u.Edit(ctx, s.ID, domain.StudentPatch{NIK: &nik}, 2); err != nil || same.Version != 2 {
		t.Errorf("same NIK: version %d, %v, want no change", same.Version, err)
	}
	other := "3201019999990002"
	if changed, err := u.Edit(ctx, s.ID, domain.StudentPatch{NIK: &other}, 2); err != nil || changed.Version != 3 {
		t.Errorf("new NIK with the same last four: version %d, %v, want a change", changed.Version, err)
	}
	// Clearing the NIK removes the stored one.
	empty := ""
	if _, err := u.Edit(ctx, s.ID, domain.StudentPatch{NIK: &empty}, 3); err != nil || m.data.niks[s.ID] != nil {
		t.Errorf("clear NIK: %v, stored %+v", err, m.data.niks[s.ID])
	}
	if _, err := u.Edit(ctx, value.NewID(), domain.StudentPatch{Address: &addr}, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown student: err = %v", err)
	}
}

func TestWithdrawStudent(t *testing.T) {
	ctx := context.Background()
	u, m, _ := setup()
	s, err := u.Create(ctx, ahmad("k1"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u.Withdraw(ctx, s.ID, wire("2027-02-01"), "moved_away", 9); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale version: err = %v", err)
	}
	// AC-034: withdrawn, an entry and one people.student_status_changed.
	w, err := u.Withdraw(ctx, s.ID, wire("2027-02-01"), "moved_away", 1)
	if err != nil || w.Status != domain.StudentWithdrawn {
		t.Fatalf("withdraw: %+v, %v", w, err)
	}
	e := m.data.events[len(m.data.events)-1]
	if e.Name != "people.student_status_changed" || payload(e)["event"] != "withdrawn" || payload(e)["statusEntryId"] == "" {
		t.Errorf("event = %s %s", e.Name, e.Payload)
	}
	if got := m.data.entries[s.ID]; len(got) != 2 || got[1].WithdrawalReason != "moved_away" {
		t.Errorf("entries = %+v", got)
	}
	// AC-062: read-only afterwards.
	addr := "Jl. Mawar 3"
	if _, err := u.Edit(ctx, s.ID, domain.StudentPatch{Address: &addr}, 2); !errors.Is(err, domain.ErrStudentReadOnly) {
		t.Errorf("edit after withdrawal: err = %v", err)
	}
	if _, err := u.Graduate(ctx, s.ID, wire("2027-06-20"), 2); !errors.Is(err, domain.ErrStudentNotActive) {
		t.Errorf("graduate after withdrawal: err = %v", err)
	}
}

func TestListStudents(t *testing.T) {
	ctx := context.Background()
	u, _, _ := setup()
	for _, c := range []CreateStudent{ahmad("k1"), siti("k2")} {
		if _, err := u.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	page, _, err := u.List(ctx, " AHMAD ", "", 0)
	if err != nil || len(page) != 1 || page[0].FullName != "Ahmad Fauzi" {
		t.Errorf("q=ahmad: %+v, %v", page, err)
	}
	if page, _, _ := u.List(ctx, "", "", 500); len(page) != 2 {
		t.Errorf("all: %d", len(page))
	}
}

func TestStoreErrorsRollBack(t *testing.T) {
	u, m, _ := setup()
	u.events = failingEvents{}
	if _, err := u.Create(context.Background(), ahmad("k1")); !errors.Is(err, errBoom) {
		t.Errorf("err = %v", err)
	}
	if len(m.data.students) != 0 {
		t.Error("student kept after a failed publish")
	}
}

type failingEvents struct{ events }

func (failingEvents) StudentCreated(context.Context, domain.Student, string, time.Time) (event.Event, error) {
	return event.Event{}, errBoom
}

// wire is a valid wire date for a test literal.
func wire(s string) value.Date {
	v, err := value.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return v
}
