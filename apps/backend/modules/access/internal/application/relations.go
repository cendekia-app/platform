package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// ErrNotFound is a record outside the caller's relation. Callers answer it as
// 404 not-found, never 403, so the record's existence is not revealed
// (BR-005).
var ErrNotFound = errors.New("access: not found")

// ErrSubjectNotAccount is a maker check whose request subject is not an
// AccountID. Callers answer it as 500: the request is refused, never allowed.
var ErrSubjectNotAccount = errors.New("access: request subject is not an account ID")

// ErrSamePerson is a check of a record the caller requested, recorded, holds
// or is. Callers answer it as 422 same-person-refused (FR-014, FR-024).
var ErrSamePerson = errors.New("access: same person refused")

// StaffDirectory finds a signed-in account's staff record in the scoped unit
// (people). Board accounts have none.
type StaffDirectory interface {
	StaffOf(ctx context.Context, subject string) (staff value.ID, ok bool, err error)
}

// RosterRelations reads the homeroom relation from roster on a school day.
type RosterRelations interface {
	// ClassGroupsLedBy lists the class groups staff leads on day on.
	ClassGroupsLedBy(ctx context.Context, staff value.ID, on value.Date) ([]value.ID, error)
	// ClassGroupOf is the class group student is enrolled in on day on; ok is
	// false when the student is in none.
	ClassGroupOf(ctx context.Context, student value.ID, on value.Date) (group value.ID, ok bool, err error)
}

// Target names the record an operation acts on; set only the fields that
// apply. It mirrors access.Target. A guardian record is checked through the
// student it is linked to: a guardian is in relation when one of their
// students is (spec 0005, "Relation resolution").
type Target struct {
	StudentID    *value.ID
	ClassGroupID *value.ID
	HolderStaff  *value.ID  // custody holder or record creator
	Maker        *value.ID  // account that requested, recorded or holds the record (FR-024)
	On           value.Date // zero means today in Asia/Jakarta
}

// Filter limits a list to what the caller may see. It mirrors access.Filter:
// All means no limit; otherwise only the listed class groups or the records
// of the custody holder.
type Filter struct {
	All         bool
	ClassGroups []value.ID
	HolderStaff *value.ID
}

// Relations applies the relations of own cells to records (FR-004, FR-005,
// FR-007, FR-009). Answers from people and roster are remembered for ttl per
// staff and day (NFR-002) and dropped when a homeroom or enrolment changes.
//
// A permission whose own cell has no relation here (own exports, own
// notifications, a teller's own request) is checked by the module that owns
// the record against its maker: Can allows it and Filter lists nothing.
type Relations struct {
	authz  *Authorizer
	staff  StaffDirectory
	roster RosterRelations
	clock  value.Clock

	staffOf *ttlCache[staffKey, staffEntry]
	led     *ttlCache[dayKey, []value.ID]
	classOf *ttlCache[dayKey, classEntry]
}

type staffKey struct {
	subject string
	unit    value.ID
}

type staffEntry struct {
	id value.ID
	ok bool
}

type dayKey struct {
	id value.ID
	on value.Date
}

type classEntry struct {
	group value.ID
	ok    bool
}

// NewRelations returns the relation checks over az's role decisions.
func NewRelations(az *Authorizer, staff StaffDirectory, roster RosterRelations, ttl time.Duration, clock value.Clock) *Relations {
	return &Relations{
		authz: az, staff: staff, roster: roster, clock: clock,
		staffOf: newTTLCache[staffKey, staffEntry](ttl, clock),
		led:     newTTLCache[dayKey, []value.ID](ttl, clock),
		classOf: newTTLCache[dayKey, classEntry](ttl, clock),
	}
}

// Can returns nil when the caller may act on t under permission, an error
// wrapping authz.ErrForbidden when no role holds it, ErrSamePerson when the
// permission excludes the record's maker and the caller is that maker, and
// ErrNotFound when the record is outside every relation the caller holds it
// with.
func (r *Relations) Can(ctx context.Context, permission string, t Target) error {
	h, err := r.authz.hold(ctx, permission)
	if err != nil {
		return err
	}
	maker, err := isMaker(ctx, permission, t)
	if err != nil {
		return err
	}
	if maker {
		return fmt.Errorf("%w: %s on the caller's own record", ErrSamePerson, permission)
	}
	if h.all {
		return nil
	}
	on := r.day(t.On)
	for _, rel := range h.relations {
		ok, err := r.holds(ctx, rel, t, on)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	return fmt.Errorf("%w: %s outside the caller's relation", ErrNotFound, permission)
}

// Filter returns what the caller may list under permission on day on.
func (r *Relations) Filter(ctx context.Context, permission string, on value.Date) (Filter, error) {
	h, err := r.authz.hold(ctx, permission)
	if err != nil {
		return Filter{}, err
	}
	if h.all {
		return Filter{All: true}, nil
	}
	on = r.day(on)
	var f Filter
	for _, rel := range h.relations {
		switch rel {
		case domain.RelationClass:
			groups, err := r.ledByCaller(ctx, on)
			if err != nil {
				return Filter{}, err
			}
			f.ClassGroups = append(f.ClassGroups, groups...)
		case domain.RelationCustody:
			staff, ok, err := r.callerStaff(ctx)
			if err != nil {
				return Filter{}, err
			}
			if ok {
				f.HolderStaff = &staff
			}
		case domain.RelationNone:
			// Listed by the owning module against the maker.
		}
	}
	return f, nil
}

// HomeroomAssigned drops the cached class groups of the staff whose homeroom
// changed, so the relation moves on the effective date (FR-008).
func (r *Relations) HomeroomAssigned(staff ...value.ID) {
	r.led.drop(func(k dayKey) bool { return slices.Contains(staff, k.id) })
}

// EnrolmentChanged drops the cached class group of student.
func (r *Relations) EnrolmentChanged(student value.ID) {
	r.classOf.drop(func(k dayKey) bool { return k.id == student })
}

func (r *Relations) holds(ctx context.Context, rel domain.Relation, t Target, on value.Date) (bool, error) {
	switch rel {
	case domain.RelationNone:
		return true, nil
	case domain.RelationCustody:
		if t.HolderStaff == nil {
			return false, nil
		}
		staff, ok, err := r.callerStaff(ctx)
		return ok && staff == *t.HolderStaff, err
	case domain.RelationClass:
		group, ok, err := r.groupOf(ctx, t, on)
		if err != nil || !ok {
			return false, err
		}
		groups, err := r.ledByCaller(ctx, on)
		return slices.Contains(groups, group), err
	}
	return false, nil
}

// groupOf is the class group the target belongs to on day on.
func (r *Relations) groupOf(ctx context.Context, t Target, on value.Date) (value.ID, bool, error) {
	switch {
	case t.ClassGroupID != nil:
		return *t.ClassGroupID, true, nil
	case t.StudentID != nil:
		k := dayKey{*t.StudentID, on}
		if e, ok := r.classOf.get(k); ok {
			return e.group, e.ok, nil
		}
		g, ok, err := r.roster.ClassGroupOf(ctx, *t.StudentID, on)
		if err != nil {
			return value.ID{}, false, fmt.Errorf("class group of student: %w", err)
		}
		r.classOf.put(k, classEntry{g, ok})
		return g, ok, nil
	}
	return value.ID{}, false, nil
}

// ledByCaller lists the class groups the caller leads on day on.
func (r *Relations) ledByCaller(ctx context.Context, on value.Date) ([]value.ID, error) {
	staff, ok, err := r.callerStaff(ctx)
	if err != nil || !ok {
		return nil, err
	}
	k := dayKey{staff, on}
	if groups, ok := r.led.get(k); ok {
		return groups, nil
	}
	groups, err := r.roster.ClassGroupsLedBy(ctx, staff, on)
	if err != nil {
		return nil, fmt.Errorf("class groups led: %w", err)
	}
	r.led.put(k, groups)
	return groups, nil
}

// callerStaff is the caller's staff record in the scoped unit.
func (r *Relations) callerStaff(ctx context.Context) (value.ID, bool, error) {
	subject, _ := tenancy.SubjectFrom(ctx)
	scope, _ := tenancy.From(ctx)
	k := staffKey{subject, scope.Unit}
	if e, ok := r.staffOf.get(k); ok {
		return e.id, e.ok, nil
	}
	id, ok, err := r.staff.StaffOf(ctx, subject)
	if err != nil {
		return value.ID{}, false, fmt.Errorf("staff of caller: %w", err)
	}
	r.staffOf.put(k, staffEntry{id, ok})
	return id, ok, nil
}

// isMaker reports whether permission excludes t's maker and the caller is
// that maker. The maker is checked per record, so holding both roles is
// allowed (BR-004). The request subject is the caller's AccountID (spec 0003,
// ST-02.3); a subject that is not one cannot be compared with the maker, so
// the check fails closed with ErrSubjectNotAccount instead of letting the
// maker approve their own record.
func isMaker(ctx context.Context, permission string, t Target) (bool, error) {
	if t.Maker == nil || !domain.ExcludesMaker(permission) {
		return false, nil
	}
	subject, _ := tenancy.SubjectFrom(ctx)
	caller, err := value.ParseID(subject)
	if err != nil {
		return false, fmt.Errorf("%w: %s needs the maker check", ErrSubjectNotAccount, permission)
	}
	return caller == *t.Maker, nil
}

func (r *Relations) day(on value.Date) value.Date {
	if on.IsZero() {
		return value.Today(r.clock)
	}
	return on
}
