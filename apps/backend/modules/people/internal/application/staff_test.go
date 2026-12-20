package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// memStaff is an in-memory StaffStore and StaffWriter; Write keeps its changes even when fn fails, which the tests
// below never rely on.
type memStaff struct {
	staff      map[value.ID]domain.Staff
	published  []event.Event
	audited    []AuditEntry
	tokens     map[string]value.ID
	remembered [][]byte
	inFlight   int // Remember answers ErrKeyInFlight this many times
	attempts   []Attempts
}

func newMem() *memStaff {
	return &memStaff{staff: map[value.ID]domain.Staff{}, tokens: map[string]value.ID{}}
}

func (m *memStaff) Get(_ context.Context, id value.ID) (domain.Staff, error) {
	s, ok := m.staff[id]
	if !ok {
		return domain.Staff{}, domain.ErrNotFound
	}
	return s, nil
}
func (m *memStaff) List(context.Context, StaffQuery) ([]domain.Staff, string, error) {
	return nil, "", nil
}
func (m *memStaff) Write(_ context.Context, fn func(StaffWriter) error) error { return fn(m) }
func (m *memStaff) OwnerOf(_ context.Context, a value.ID) (value.ID, error) {
	for id, s := range m.staff {
		for _, x := range s.Assignments {
			if x.ID == a {
				return id, nil
			}
		}
	}
	return value.ID{}, domain.ErrNotFound
}
func (m *memStaff) Attempt(_ context.Context, a Attempts, _, record bool) error {
	if record {
		m.attempts = append(m.attempts, a)
	}
	return nil
}
func (m *memStaff) Insert(_ context.Context, s domain.Staff, _ string) error {
	m.staff[s.ID] = s
	return nil
}
func (m *memStaff) Update(_ context.Context, s domain.Staff, _ int32, _ StaffNIKChange) error {
	m.staff[s.ID] = s
	return nil
}
func (m *memStaff) AddAssignment(_ context.Context, id value.ID, a domain.StaffAssignment) error {
	s := m.staff[id]
	s.Assignments = append(s.Assignments, a)
	m.staff[id] = s
	return nil
}
func (m *memStaff) SaveAssignment(_ context.Context, a domain.StaffAssignment, _ int32) error {
	for id, s := range m.staff {
		for i, x := range s.Assignments {
			if x.ID == a.ID {
				s.Assignments[i] = a
				m.staff[id] = s
			}
		}
	}
	return nil
}
func (m *memStaff) Match(context.Context, []byte, string, string, string) ([]StaffMatchRow, error) {
	return nil, nil
}
func (m *memStaff) IssueMatch(context.Context, string, value.ID, []byte, time.Time) error { return nil }
func (m *memStaff) RedeemMatch(context.Context, string, []byte, time.Time) (value.ID, error) {
	return value.ID{}, domain.ErrNoStaffMatch
}
func (m *memStaff) Replay(context.Context, string, []byte) (value.ID, bool, error) {
	return value.ID{}, false, nil
}
func (m *memStaff) Remember(_ context.Context, _ string, request []byte, _ value.ID) error {
	if m.inFlight > 0 {
		m.inFlight--
		return ErrKeyInFlight
	}
	m.remembered = append(m.remembered, request)
	return nil
}
func (m *memStaff) Audit(_ context.Context, a AuditEntry) error {
	m.audited = append(m.audited, a)
	return nil
}
func (m *memStaff) Publish(_ context.Context, e event.Event) error {
	m.published = append(m.published, e)
	return nil
}

type staffEvents struct{ left []int32 }

func (s *staffEvents) AssignmentEnded(_ context.Context, _ domain.StaffAssignment, _ value.ID, left int32, at time.Time) (event.Event, error) {
	s.left = append(s.left, left)
	return event.New("people.staff_assignment_ended", value.NewID(), at, struct{}{})
}

type noSealer struct{}

func (noSealer) Seal(context.Context, value.ID, string) (SealedNIK, error) {
	return SealedNIK{LastFour: "0001"}, nil
}
func (noSealer) Digest(v string) ([]byte, error) { return []byte("keyed:" + v), nil }

func TestStaffAssignments(t *testing.T) {
	ctx := tenancy.WithSubject(t.Context(), "u1")
	store, ev := newMem(), &staffEvents{}
	u := NewStaff(store, noSealer{}, ev, value.FixedClock{T: time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)})
	start := day("2026-07-01")
	s, err := u.Create(ctx, "k1", domain.StaffInput{FullName: "Rina Susanti", Gender: "female", NUPTK: "1234567890123456", Position: "teacher", StartsOn: start})
	if err != nil || len(store.audited) != 1 {
		t.Fatalf("create: %v, audited %d", err, len(store.audited))
	}
	if _, err := u.AddAssignment(ctx, "k", "u1", &s.ID, "", "teacher", start); !errors.Is(err, domain.ErrAssignmentExists) {
		t.Fatalf("duplicate position: %v", err)
	}
	extra, err := u.AddAssignment(ctx, "k", "u1", &s.ID, "", "treasurer", start)
	if err != nil {
		t.Fatal(err)
	}
	// Ending one of two assignments leaves one, and the event carries that count once.
	if _, _, err := u.End(ctx, extra.ID, 1, day("2027-03-31")); err != nil {
		t.Fatal(err)
	}
	if len(store.published) != 1 || len(ev.left) != 1 || ev.left[0] != 1 {
		t.Fatalf("ending published %d events with left %v, want one with 1", len(store.published), ev.left)
	}
	if _, _, err := u.End(ctx, extra.ID, 2, day("2027-04-01")); !errors.Is(err, domain.ErrAssignmentEnded) {
		t.Fatalf("second end: %v", err)
	}
	if len(store.published) != 1 {
		t.Fatalf("a refused end published an event")
	}
	if _, _, err := u.End(ctx, s.Assignments[0].ID, 1, day("2027-03-31")); err != nil || ev.left[1] != 0 {
		t.Fatalf("ending the last assignment: %v, left %v", err, ev.left)
	}
}

func day(s string) value.Date {
	d, err := value.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestStaffFailsClosedWithoutSubject(t *testing.T) {
	u := NewStaff(newMem(), noSealer{}, &staffEvents{}, value.FixedClock{T: time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)})
	in := domain.StaffInput{FullName: "Rina Susanti", Gender: "female", Position: "teacher", StartsOn: day("2026-07-01")}
	if _, err := u.Create(t.Context(), "k", in); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("create without a subject: %v", err)
	}
	if _, err := u.Match(t.Context(), "", MatchInput{NUPTK: "1234567890123456"}, nil); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("match without a subject: %v", err)
	}
}

// The stored fingerprint is a keyed digest of the whole request: it never holds the NIP, phone or email.
func TestStaffFingerprintIsKeyed(t *testing.T) {
	store := newMem()
	u := NewStaff(store, noSealer{}, &staffEvents{}, value.FixedClock{T: time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)})
	in := domain.StaffInput{FullName: "Rina Susanti", Gender: "female", NIP: "198001012005012001", Phone: "+6281234567890", Position: "teacher", StartsOn: day("2026-07-01")}
	if _, err := u.Create(tenancy.WithSubject(t.Context(), "u1"), "k", in); err != nil {
		t.Fatal(err)
	}
	if len(store.remembered) != 1 || !strings.HasPrefix(string(store.remembered[0]), "keyed:") {
		t.Fatalf("fingerprint %q is not the keyed digest", store.remembered)
	}
}

// When another request holds the idempotency key, the write runs again and replays that request's result.
func TestStaffRetriesWhenKeyIsInFlight(t *testing.T) {
	store := newMem()
	store.inFlight = 1
	u := NewStaff(store, noSealer{}, &staffEvents{}, value.FixedClock{T: time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)})
	in := domain.StaffInput{FullName: "Rina Susanti", Gender: "female", Position: "teacher", StartsOn: day("2026-07-01")}
	if _, err := u.Create(tenancy.WithSubject(t.Context(), "u1"), "k", in); err != nil {
		t.Fatalf("create with a key in flight: %v", err)
	}
}
