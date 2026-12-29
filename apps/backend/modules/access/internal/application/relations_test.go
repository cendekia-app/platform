package application_test

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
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
	// duringLed and duringClass run once inside the next read of their kind,
	// after the answer is taken: the roster changes while a stale answer is
	// on its way back.
	duringLed, duringClass func()
}

func once(f *func()) {
	if d := *f; d != nil {
		*f = nil
		d()
	}
}

func (f *fakeRoster) ClassGroupsLedBy(_ context.Context, staff value.ID, on value.Date) ([]value.ID, error) {
	f.ledReads.Add(1)
	var groups []value.ID
	for _, h := range f.homerooms {
		if h.staff == staff && !on.Before(h.from) && (h.until.IsZero() || !on.After(h.until)) {
			groups = append(groups, h.group)
		}
	}
	once(&f.duringLed)
	return groups, nil
}

func (f *fakeRoster) ClassGroupOf(_ context.Context, student value.ID, _ value.Date) (value.ID, bool, error) {
	f.classReads.Add(1)
	g, ok := f.enrolments[student]
	once(&f.duringClass)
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
	authorizer           *application.Authorizer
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
	s.authorizer = application.NewAuthorizer(s.memberships, nil, time.Minute, clock, false)
	s.relations = application.NewRelations(s.authorizer, staff, s.roster, time.Minute, clock)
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

// A homeroom or enrolment change that lands while the roster is being read
// must not leave the answer from before it in the cache, where it would keep
// a former homeroom teacher's access for the cache's lifetime (CWE-863).
func TestChangeDuringARosterReadIsNotKept(t *testing.T) {
	t.Parallel()
	today := value.Today(testClock)

	// Student 7A moves to 7B while their class is being read.
	s := newSchool(t, testClock)
	ctx := s.as("teacher-a")
	if err := s.relations.Can(ctx, "roster.class_group.read", application.Target{ClassGroupID: ptr(s.class7A), On: today}); err != nil {
		t.Fatalf("warm teacher A's classes: %v", err)
	}
	s.roster.duringClass = func() {
		s.roster.enrolments[s.student7A] = s.class7B
		s.relations.EnrolmentChanged(s.student7A)
	}
	student := application.Target{StudentID: ptr(s.student7A), On: today}
	for i := range 2 {
		if err := s.relations.Can(ctx, "finance.deposit.read", student); !errors.Is(err, application.ErrNotFound) {
			t.Errorf("call %d on a student who left 7A during the read: %v, want not found", i+1, err)
		}
	}

	// Teacher A loses 7A while their classes are being read.
	s = newSchool(t, testClock)
	ctx = s.as("teacher-a")
	s.roster.duringLed = func() {
		s.roster.homerooms = slices.DeleteFunc(s.roster.homerooms, func(h homeroom) bool { return h.staff == s.teacherA })
		s.relations.HomeroomAssigned(s.teacherA)
	}
	class := application.Target{ClassGroupID: ptr(s.class7A), On: today}
	for i := range 2 {
		if err := s.relations.Can(ctx, "roster.class_group.read", class); !errors.Is(err, application.ErrNotFound) {
			t.Errorf("call %d on a class taken away during the read: %v, want not found", i+1, err)
		}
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
	// Which of the two matched depends on the row, so the trail names both.
	if role, err := s.authorizer.AuthorizeRole(s.as("both"), "finance.deposit.read"); err != nil || role != "teller,homeroom_teacher" {
		t.Errorf("role of a read through two relations = %q, %v", role, err)
	}
	// An account without a staff record holds no own relation.
	s.memberships.access["no-staff"] = member(false, domain.HomeroomTeacher)
	f, err = s.relations.Filter(s.as("no-staff"), "roster.enrolment.read", value.Date{})
	if err != nil || f.All || len(f.ClassGroups) != 0 || f.HolderStaff != nil {
		t.Errorf("no staff record filter = %+v, %v; want nothing", f, err)
	}
}

// unitRoster answers ClassGroupsLedBy from the unit the request is scoped
// to, as the roster's row policy does.
type unitRoster struct {
	led map[value.ID][]value.ID // unit → class groups the staff leads there
}

func (u unitRoster) ClassGroupsLedBy(ctx context.Context, _ value.ID, _ value.Date) ([]value.ID, error) {
	scope, _ := tenancy.From(ctx)
	return u.led[scope.Unit], nil
}

func (unitRoster) ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, bool, error) {
	return value.ID{}, false, nil
}

// A teacher who leads a class in two units sees, in each unit, only the
// class read in that unit: a cached answer from one unit is never reused in
// the other.
func TestLedClassesAreKeptPerUnit(t *testing.T) {
	t.Parallel()
	unitA, unitB := value.NewID(), value.NewID()
	classA, classB, teacher := value.NewID(), value.NewID(), value.NewID()
	memberships := &fakeMemberships{access: map[string]application.Access{
		"teacher": member(false, domain.HomeroomTeacher),
	}}
	az := application.NewAuthorizer(memberships, nil, time.Minute, testClock, false)
	roster := unitRoster{led: map[value.ID][]value.ID{unitA: {classA}, unitB: {classB}}}
	r := application.NewRelations(az, fakeStaff{"teacher": teacher}, roster, time.Minute, testClock)

	for _, tc := range []struct {
		unit, want value.ID
	}{{unitA, classA}, {unitB, classB}, {unitA, classA}} {
		f, err := r.Filter(inUnit("teacher", tc.unit, true), "roster.enrolment.read", value.Date{})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(f.ClassGroups, []value.ID{tc.want}) {
			t.Fatalf("filter in unit %v = %v, want %v", tc.unit, f.ClassGroups, tc.want)
		}
	}
}

func TestRelationDecisions(t *testing.T) {
	s := newSchool(t, testClock)
	for _, tc := range []struct {
		subject, permission string
		target              application.Target
		all                 bool
		want                error
	}{
		{"teacher-a", "roster.class_group.read", application.Target{ClassGroupID: &s.class7A}, false, nil},
		{"teacher-a", "roster.class_group.read", application.Target{ClassGroupID: &s.class7B}, false, application.ErrNotFound},
		{"teller-1", "finance.handover.read", application.Target{HolderStaff: &s.teller1}, false, nil},
		{"teller-1", "finance.handover.read", application.Target{HolderStaff: &s.teller2}, false, application.ErrNotFound},
		{"board", "finance.account.read", application.Target{}, true, nil},
		{"board", "finance.deposit.create", application.Target{}, false, authz.ErrForbidden},
		{"revoked", "roster.class_group.read", application.Target{}, false, authz.ErrForbidden},
	} {
		t.Run(tc.subject+"/"+tc.permission, func(t *testing.T) {
			ctx := s.as(tc.subject)
			if err := s.relations.Can(ctx, tc.permission, tc.target); !errors.Is(err, tc.want) {
				t.Fatalf("Can = %v, want %v", err, tc.want)
			}
			f, err := s.relations.Filter(ctx, tc.permission, value.Date{})
			if errors.Is(tc.want, authz.ErrForbidden) {
				if !errors.Is(err, authz.ErrForbidden) {
					t.Fatal("list allowed")
				}
				return
			}
			if err != nil || f.All != tc.all {
				t.Fatalf("filter = %v, %v", f, err)
			}
			if tc.target.ClassGroupID != nil && !slices.Equal(f.ClassGroups, []value.ID{s.class7A}) {
				t.Error("wrong class filter")
			}
			if tc.target.HolderStaff != nil && (f.HolderStaff == nil || *f.HolderStaff != s.teller1) {
				t.Error("wrong holder filter")
			}
		})
	}
}

func TestRelationSourceFailure(t *testing.T) {
	s := newSchool(t, testClock)
	az := application.NewAuthorizer(s.memberships, nil, time.Minute, testClock, false)
	r := application.NewRelations(az, nil, nil, time.Minute, testClock)
	ctx := s.as("teacher-a")
	if err := r.Can(ctx, "roster.class_group.read", application.Target{ClassGroupID: &s.class7A}); err == nil {
		t.Error("missing source granted access")
	}
	if f, err := r.Filter(ctx, "roster.class_group.read", value.Date{}); err == nil || f.All {
		t.Error("missing source granted list")
	}
}

func TestImmediateRelationWrites(t *testing.T) {
	s := newSchool(t, testClock)
	ctx := s.as("teacher-a")
	target := application.Target{ClassGroupID: &s.class7A, StudentID: &s.student7A}
	if err := s.relations.Can(ctx, "finance.deposit.read", application.Target{StudentID: &s.student7A}); err != nil {
		t.Fatal(err)
	}
	if err := s.relations.Can(ctx, "finance.deposit.read", target); err != nil {
		t.Fatal(err)
	}
	s.roster.enrolments[s.student7A] = s.class7B
	if err := s.relations.Can(ctx, "finance.deposit.create", target); !errors.Is(err, application.ErrNotFound) {
		t.Error("inconsistent target allowed")
	}
	if err := s.relations.Can(ctx, "finance.deposit.create", application.Target{StudentID: &s.student7A}); !errors.Is(err, application.ErrNotFound) {
		t.Error("stale student class")
	}
	s.roster.homerooms = nil
	if err := s.relations.Can(ctx, "finance.deposit.create", application.Target{ClassGroupID: &s.class7A}); !errors.Is(err, application.ErrNotFound) {
		t.Error("stale homeroom")
	}
	if f, err := s.relations.Filter(ctx, "finance.deposit.create", value.Date{}); err != nil || len(f.ClassGroups) != 0 || f.All {
		t.Error("stale write filter", err)
	}
	staff := fakeStaff{"teller-1": s.teller1}
	az := application.NewAuthorizer(s.memberships, nil, time.Minute, testClock, false)
	r := application.NewRelations(az, staff, s.roster, time.Minute, testClock)
	teller := s.as("teller-1")
	held := application.Target{HolderStaff: &s.teller1}
	if err := r.Can(teller, "finance.handover.read", held); err != nil {
		t.Fatal(err)
	}
	delete(staff, "teller-1")
	if err := r.Can(teller, "finance.handover.create", held); !errors.Is(err, application.ErrNotFound) {
		t.Error("stale staff")
	}
	if f, err := r.Filter(teller, "finance.handover.create", value.Date{}); err != nil || f.HolderStaff != nil || f.All {
		t.Error("stale custody filter")
	}
}

func TestAccountAndStaffOwnership(t *testing.T) {
	caller, maker, staff := value.NewID(), value.NewID(), value.NewID()
	members := &fakeMemberships{access: map[string]application.Access{caller.String(): member(false, domain.Principal)}}
	az := application.NewAuthorizer(members, nil, time.Minute, testClock, false)
	r := application.NewRelations(az, fakeStaff{caller.String(): staff, maker.String(): staff}, &fakeRoster{}, time.Minute, testClock)
	ctx := inUnit(caller.String(), value.NewID(), true)
	if err := r.Can(ctx, "finance.correction.approve", application.Target{Maker: &maker}); !errors.Is(err, application.ErrSamePerson) {
		t.Error("relinked account approved its own correction", err)
	}
	if err := r.Can(ctx, "notify.notification.read", application.Target{Maker: &maker}); !errors.Is(err, application.ErrNotFound) {
		t.Error("peer notification visible", err)
	}
	if err := r.Can(ctx, "notify.notification.read", application.Target{Maker: &caller}); err != nil {
		t.Error("own notification refused", err)
	}
}

func TestStaffReadAtDateBoundary(t *testing.T) {
	t.Parallel()
	clock := &value.FixedClock{T: time.Date(2027, 1, 4, 16, 59, 59, 0, time.UTC)}
	s := newSchool(t, clock)
	staff := fakeStaff{"teacher-a": s.teacherA}
	az := application.NewAuthorizer(s.memberships, nil, time.Minute, clock, false)
	r := application.NewRelations(az, staff, s.roster, time.Minute, clock)
	ctx := s.as("teacher-a")
	target := application.Target{ClassGroupID: ptr(s.class7A)}
	if err := r.Can(ctx, "finance.account.read", target); err != nil {
		t.Fatal(err)
	}
	delete(staff, "teacher-a")
	clock.T = clock.T.Add(time.Second)
	if err := r.Can(ctx, "finance.account.read", target); err == nil {
		t.Fatal("yesterday's staff assignment still authorizes a read")
	}
}

type brokenStaff struct{}

var errDirectory = errors.New("directory down")

func (brokenStaff) StaffOf(context.Context, string) (value.ID, bool, error) {
	return value.ID{}, false, errDirectory
}

// "No staff record" and "could not look" are different answers: an inbox may be empty only for the first.
func TestCurrentStaffTellsAFailureFromAMissingRecord(t *testing.T) {
	t.Parallel()
	s := newSchool(t, testClock)
	if _, err := s.relations.CurrentStaff(s.as("treasurer")); !errors.Is(err, authz.ErrForbidden) {
		t.Errorf("no record = %v, want forbidden", err)
	}
	r := application.NewRelations(s.authorizer, brokenStaff{}, s.roster, time.Minute, testClock)
	if _, err := r.CurrentStaff(s.as("teacher-a")); !errors.Is(err, errDirectory) || errors.Is(err, authz.ErrForbidden) {
		t.Errorf("failed lookup = %v, want the failure", err)
	}
}

// Money rules ask who the caller is now, so a role that was taken away is gone on the next question, cache or not.
func TestCurrentRoles(t *testing.T) {
	s := newSchool(t, testClock)
	at := func(subject string, unit value.ID) context.Context {
		return tenancy.With(tenancy.WithSubject(t.Context(), subject), tenancy.Scope{Subject: subject, Unit: unit, Write: true})
	}
	ctx := at("teacher-a", s.unit)
	s.memberships.access["teacher-a"] = member(false, domain.HomeroomTeacher, domain.Teller)
	if got, err := s.relations.CurrentRoles(ctx); err != nil || !slices.Equal(got, []domain.Role{domain.HomeroomTeacher, domain.Teller}) {
		t.Fatalf("roles %v: %v", got, err)
	}
	s.memberships.access["teacher-a"] = member(false, domain.HomeroomTeacher)
	if got, err := s.relations.CurrentRoles(ctx); err != nil || !slices.Equal(got, []domain.Role{domain.HomeroomTeacher}) {
		t.Fatalf("after losing a role %v: %v", got, err)
	}
	s.memberships.access["reader"] = member(true, domain.FoundationBoard)
	for name, ctx := range map[string]context.Context{
		"a member who only reads": at("reader", s.unit),
		"a stranger":              at("stranger", s.unit),
		"no unit":                 at("teacher-a", value.ID{}),
		"another subject":         tenancy.WithSubject(ctx, "stranger"),
		"nobody":                  t.Context(),
	} {
		if got, err := s.relations.CurrentRoles(ctx); !errors.Is(err, authz.ErrForbidden) || got != nil {
			t.Errorf("%s holds %v: %v", name, got, err)
		}
	}
}
