package application_test

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// homeroom is one roster assignment: staff leads group from the first day
// until the last (zero: open-ended).
type homeroom struct {
	staff, group value.ID
	from, until  value.Date
}

type fakeRoster struct {
	homerooms  []homeroom
	enrolments map[value.ID]value.ID // student → class group
	ledReads   atomic.Int32
	classReads atomic.Int32
}

func (f *fakeRoster) ClassGroupsLedBy(_ context.Context, staff value.ID, on value.Date) ([]value.ID, error) {
	f.ledReads.Add(1)
	var groups []value.ID
	for _, h := range f.homerooms {
		if h.staff == staff && !on.Before(h.from) && (h.until.IsZero() || !on.After(h.until)) {
			groups = append(groups, h.group)
		}
	}
	return groups, nil
}

func (f *fakeRoster) ClassGroupOf(_ context.Context, student value.ID, _ value.Date) (value.ID, bool, error) {
	f.classReads.Add(1)
	g, ok := f.enrolments[student]
	return g, ok, nil
}

type fakeStaff map[string]value.ID

func (f fakeStaff) StaffOf(_ context.Context, subject string) (value.ID, bool, error) {
	id, ok := f[subject]
	return id, ok, nil
}

func date(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func ptr(id value.ID) *value.ID { return &id }

// school is one MTs with two class groups, their students, two homeroom
// teachers and two tellers.
type school struct {
	unit                 value.ID
	class7A, class7B     value.ID
	student7A, student7B value.ID
	teacherA, teacherB   value.ID // staff records
	teller1, teller2     value.ID
	roster               *fakeRoster
	memberships          *fakeMemberships
	relations            *application.Relations
}

func newSchool(t *testing.T, clock value.Clock) *school {
	t.Helper()
	s := &school{
		unit: value.NewID(), class7A: value.NewID(), class7B: value.NewID(),
		student7A: value.NewID(), student7B: value.NewID(),
		teacherA: value.NewID(), teacherB: value.NewID(), teller1: value.NewID(), teller2: value.NewID(),
	}
	s.roster = &fakeRoster{
		homerooms: []homeroom{
			{staff: s.teacherA, group: s.class7A, from: date(t, "2026-07-13"), until: date(t, "2027-02-14")},
			{staff: s.teacherB, group: s.class7A, from: date(t, "2027-02-15")},
			{staff: s.teacherB, group: s.class7B, from: date(t, "2026-07-13"), until: date(t, "2027-02-14")},
		},
		enrolments: map[value.ID]value.ID{s.student7A: s.class7A, s.student7B: s.class7B},
	}
	s.memberships = &fakeMemberships{access: map[string]application.Access{
		"teacher-a": member(false, domain.HomeroomTeacher),
		"teacher-b": member(false, domain.HomeroomTeacher),
		"teller-1":  member(false, domain.Teller),
		"teller-2":  member(false, domain.Teller),
		"treasurer": member(false, domain.Treasurer),
		"board":     member(true, domain.FoundationBoard),
		"both":      member(false, domain.Teller, domain.HomeroomTeacher),
	}}
	staff := fakeStaff{
		"teacher-a": s.teacherA, "teacher-b": s.teacherB,
		"teller-1": s.teller1, "teller-2": s.teller2, "both": s.teacherA,
	}
	az := application.NewAuthorizer(s.memberships, nil, time.Minute, clock, false)
	s.relations = application.NewRelations(az, staff, s.roster, time.Minute, clock)
	return s
}

func (s *school) as(subject string) context.Context {
	return inUnit(subject, s.unit, subject != "board")
}

// AC-003: a homeroom teacher of 7A lists only 7A, reads a 7A student and gets
// not-found for a 7B student.
func TestHomeroomTeacherSeesOnlyTheirClass(t *testing.T) {
	t.Parallel()
	s := newSchool(t, testClock)
	ctx := s.as("teacher-a")

	f, err := s.relations.Filter(ctx, "roster.enrolment.read", value.Date{})
	if err != nil {
		t.Fatal(err)
	}
	if f.All || !slices.Equal(f.ClassGroups, []value.ID{s.class7A}) || f.HolderStaff != nil {
		t.Errorf("enrolment filter = %+v, want only 7A", f)
	}
	if err := s.relations.Can(ctx, "people.student.read", application.Target{StudentID: ptr(s.student7A)}); err != nil {
		t.Errorf("7A student: %v", err)
	}
	err = s.relations.Can(ctx, "people.student.read", application.Target{StudentID: ptr(s.student7B)})
	if !errors.Is(err, application.ErrNotFound) {
		t.Errorf("7B student = %v, want not found", err)
	}
	// A guardian is checked through their linked student; a target naming
	// nothing in relation is not found, never allowed.
	err = s.relations.Can(ctx, "people.guardian.read", application.Target{})
	if !errors.Is(err, application.ErrNotFound) {
		t.Errorf("empty target = %v, want not found", err)
	}
}

// AC-004: the relation follows roster's effective dates, and a homeroom change
// drops the cached answers of both teachers.
func TestHomeroomChangeMovesAccessOnTheChangeDate(t *testing.T) {
	t.Parallel()
	s := newSchool(t, testClock)
	before, after := date(t, "2027-02-14"), date(t, "2027-02-15")
	deposit := func(on value.Date) application.Target {
		return application.Target{ClassGroupID: ptr(s.class7A), On: on}
	}
	for _, tc := range []struct {
		subject string
		on      value.Date
		allowed bool
	}{
		{"teacher-a", before, true},
		{"teacher-b", before, false},
		{"teacher-b", after, true},
		{"teacher-a", after, false},
	} {
		err := s.relations.Can(s.as(tc.subject), "finance.deposit.read", deposit(tc.on))
		if got := err == nil; got != tc.allowed {
			t.Errorf("%s on %s: allowed = %v, want %v (%v)", tc.subject, tc.on, got, tc.allowed, err)
		}
		if err != nil && !errors.Is(err, application.ErrNotFound) {
			t.Errorf("%s on %s: refusal must be not found: %v", tc.subject, tc.on, err)
		}
	}

	// The roster moves 7A to teacher A again from the same day; without the
	// event the cached answer would last a minute.
	today := value.Today(testClock)
	s.roster.homerooms = append(s.roster.homerooms, homeroom{staff: s.teacherA, group: s.class7B, from: today})
	ctx := s.as("teacher-a")
	if err := s.relations.Can(ctx, "roster.class_group.read", application.Target{ClassGroupID: ptr(s.class7A)}); err != nil {
		t.Fatalf("warm the cache: %v", err)
	}
	reads := s.roster.ledReads.Load()
	s.relations.HomeroomAssigned(s.teacherA, s.teacherB)
	if err := s.relations.Can(ctx, "roster.class_group.read", application.Target{ClassGroupID: ptr(s.class7B)}); err != nil {
		t.Errorf("7B after the change: %v", err)
	}
	if got := s.roster.ledReads.Load() - reads; got != 1 {
		t.Errorf("roster reads after the event = %d, want 1", got)
	}
}

// AC-005: custody records are the holder's own.
func TestCustodyRecordsAreTheHoldersOwn(t *testing.T) {
	t.Parallel()
	s := newSchool(t, testClock)
	ctx := s.as("teller-1")
	for _, perm := range []string{"finance.handover.read", "finance.cash_difference.read"} {
		if err := s.relations.Can(ctx, perm, application.Target{HolderStaff: ptr(s.teller1)}); err != nil {
			t.Errorf("%s own record: %v", perm, err)
		}
		err := s.relations.Can(ctx, perm, application.Target{HolderStaff: ptr(s.teller2)})
		if !errors.Is(err, application.ErrNotFound) {
			t.Errorf("%s of teller 2 = %v, want not found", perm, err)
		}
	}
	f, err := s.relations.Filter(ctx, "finance.handover.read", value.Date{})
	if err != nil {
		t.Fatal(err)
	}
	if f.All || f.HolderStaff == nil || *f.HolderStaff != s.teller1 || len(f.ClassGroups) != 0 {
		t.Errorf("handover filter = %+v, want teller 1's own", f)
	}
}

// AC-020: on a warm cache, 100 reads in a minute cost one membership query and
// one roster relation query.
func TestWarmCacheCostsNoRoundTrip(t *testing.T) {
	t.Parallel()
	s := newSchool(t, testClock)
	ctx := s.as("teacher-a")
	for i := range 100 {
		var err error
		if i%2 == 0 {
			_, err = s.relations.Filter(ctx, "roster.enrolment.read", value.Date{})
		} else {
			err = s.relations.Can(ctx, "finance.account.read", application.Target{ClassGroupID: ptr(s.class7A)})
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := s.memberships.reads.Load(); got != 1 {
		t.Errorf("membership queries = %d, want 1", got)
	}
	if got := s.roster.ledReads.Load(); got != 1 {
		t.Errorf("roster relation queries = %d, want 1", got)
	}
	// One student read many times asks roster for their class group once.
	for range 10 {
		if err := s.relations.Can(ctx, "people.student.read", application.Target{StudentID: ptr(s.student7A)}); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.roster.classReads.Load(); got != 1 {
		t.Errorf("class group reads = %d, want 1", got)
	}
	s.relations.EnrolmentChanged(s.student7A)
	if err := s.relations.Can(ctx, "people.student.read", application.Target{StudentID: ptr(s.student7A)}); err != nil {
		t.Fatal(err)
	}
	if got := s.roster.classReads.Load(); got != 2 {
		t.Errorf("class group reads after an enrolment change = %d, want 2", got)
	}
}

func TestRelationsAllAndRefusals(t *testing.T) {
	t.Parallel()
	s := newSchool(t, testClock)
	outside := application.Target{StudentID: ptr(s.student7B)}

	// Y cells see every record of the unit.
	for _, subject := range []string{"treasurer", "board"} {
		if err := s.relations.Can(s.as(subject), "finance.account.read", outside); err != nil {
			t.Errorf("%s: %v", subject, err)
		}
		f, err := s.relations.Filter(s.as(subject), "finance.account.read", value.Date{})
		if err != nil || !f.All {
			t.Errorf("%s filter = %+v, %v; want all", subject, f, err)
		}
	}
	// A role without the permission is forbidden, never not found.
	err := s.relations.Can(s.as("teller-1"), "access.membership.read", outside)
	if !errors.Is(err, authz.ErrForbidden) {
		t.Errorf("teller on memberships = %v, want forbidden", err)
	}
	if _, err := s.relations.Filter(s.as("board"), "finance.deposit.create", value.Date{}); !errors.Is(err, authz.ErrForbidden) {
		t.Errorf("board writing = %v, want forbidden", err)
	}
	// A teller who is also a homeroom teacher holds deposits through both
	// relations: their own custody and their class.
	f, err := s.relations.Filter(s.as("both"), "finance.deposit.read", value.Date{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.ClassGroups, []value.ID{s.class7A}) || f.HolderStaff == nil {
		t.Errorf("teller and homeroom filter = %+v, want class 7A and own custody", f)
	}
	// An account without a staff record holds no own relation.
	s.memberships.access["no-staff"] = member(false, domain.HomeroomTeacher)
	f, err = s.relations.Filter(s.as("no-staff"), "roster.enrolment.read", value.Date{})
	if err != nil || f.All || len(f.ClassGroups) != 0 || f.HolderStaff != nil {
		t.Errorf("no staff record filter = %+v, %v; want nothing", f, err)
	}
}
