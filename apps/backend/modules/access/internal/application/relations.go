package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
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
	on      value.Date
	subject string
	unit    value.ID
}

type staffEntry struct {
	id value.ID
	ok bool
}

// dayKey keys a roster answer by the unit it was read in as well as the
// record and day: the roster reads run under the unit's row policy, and a
// staff member can lead classes in more than one unit.
type dayKey struct {
	unit value.ID
	id   value.ID
	on   value.Date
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
	maker, err := r.isMaker(ctx, permission, t)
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
		ok, err := r.holds(ctx, rel, t, on, h.fresh)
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
			groups, err := r.ledByCaller(ctx, on, h.fresh)
			if err != nil {
				return Filter{}, err
			}
			f.ClassGroups = append(f.ClassGroups, groups...)
		case domain.RelationCustody:
			staff, ok, err := r.callerStaff(ctx, h.fresh)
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

func (r *Relations) holds(ctx context.Context, rel domain.Relation, t Target, on value.Date, fresh bool) (bool, error) {
	switch rel {
	case domain.RelationNone:
		subject, ok := tenancy.SubjectFrom(ctx)
		return t.Maker == nil || (ok && subject == t.Maker.String()), nil
	case domain.RelationCustody:
		if t.HolderStaff == nil {
			return false, nil
		}
		staff, ok, err := r.callerStaff(ctx, fresh)
		return ok && staff == *t.HolderStaff, err
	case domain.RelationClass:
		group, ok, err := r.groupOf(ctx, t, on, fresh)
		if err != nil || !ok {
			return false, err
		}
		groups, err := r.ledByCaller(ctx, on, fresh)
		return slices.Contains(groups, group), err
	}
	return false, nil
}

// groupOf is the class group the target belongs to on day on.
func (r *Relations) groupOf(ctx context.Context, t Target, on value.Date, fresh bool) (value.ID, bool, error) {
	switch {
	case t.ClassGroupID != nil && t.StudentID == nil:
		return *t.ClassGroupID, true, nil
	case t.StudentID != nil:
		if r.roster == nil {
			return value.ID{}, false, ErrNotFound
		}
		e, err := r.classOf.load(dayKey{unitOf(ctx), *t.StudentID, on}, fresh, func() (classEntry, error) {
			g, ok, err := r.roster.ClassGroupOf(ctx, *t.StudentID, on)
			if err != nil {
				return classEntry{}, fmt.Errorf("class group of student: %w", err)
			}
			return classEntry{g, ok}, nil
		})
		return e.group, e.ok && (t.ClassGroupID == nil || e.group == *t.ClassGroupID), err
	}
	return value.ID{}, false, nil
}

// ledByCaller lists the class groups the caller leads on day on.
func (r *Relations) ledByCaller(ctx context.Context, on value.Date, fresh bool) ([]value.ID, error) {
	staff, ok, err := r.callerStaff(ctx, fresh)
	if err != nil || !ok {
		return nil, err
	}
	return r.groups(ctx, staff, on, fresh)
}

func (r *Relations) groups(ctx context.Context, staff value.ID, on value.Date, fresh bool) ([]value.ID, error) {
	if r.roster == nil {
		return nil, ErrNotFound
	}
	return r.led.load(dayKey{unitOf(ctx), staff, on}, fresh, func() ([]value.ID, error) {
		groups, err := r.roster.ClassGroupsLedBy(ctx, staff, on)
		if err != nil {
			return nil, fmt.Errorf("class groups led: %w", err)
		}
		return groups, nil
	})
}

// unitOf is the unit the request is scoped to; the zero ID outside one.
func unitOf(ctx context.Context) value.ID {
	scope, _ := tenancy.From(ctx)
	return scope.Unit
}

// callerStaff is the caller's staff record in the scoped unit.
func (r *Relations) callerStaff(ctx context.Context, fresh bool) (value.ID, bool, error) {
	if r.staff == nil {
		return value.ID{}, false, ErrNotFound
	}
	subject, _ := tenancy.SubjectFrom(ctx)
	scope, _ := tenancy.From(ctx)
	e, err := r.staffOf.load(staffKey{on: value.Today(r.clock), subject: subject, unit: scope.Unit}, fresh, func() (staffEntry, error) {
		id, ok, err := r.staff.StaffOf(ctx, subject)
		if err != nil {
			return staffEntry{}, fmt.Errorf("staff of caller: %w", err)
		}
		return staffEntry{id, ok}, nil
	})
	return e.id, e.ok, err
}

// isMaker reports whether permission excludes t's maker and the caller is
// that maker. The maker is checked per record, so holding both roles is
// allowed (BR-004). The request subject is the caller's AccountID (spec 0003,
// ST-02.3); a subject that is not one cannot be compared with the maker, so
// the check fails closed with ErrSubjectNotAccount instead of letting the
// maker approve their own record.
func (r *Relations) isMaker(ctx context.Context, permission string, t Target) (bool, error) {
	if t.Maker == nil || !domain.ExcludesMaker(permission) {
		return false, nil
	}
	subject, _ := tenancy.SubjectFrom(ctx)
	caller, err := value.ParseID(subject)
	if err != nil {
		return false, fmt.Errorf("%w: %s needs the maker check", ErrSubjectNotAccount, permission)
	}
	if caller == *t.Maker {
		return true, nil
	}
	staff, ok, err := r.callerStaff(ctx, true)
	if err != nil || !ok {
		return false, authz.ErrForbidden
	}
	maker, ok, err := r.staff.StaffOf(ctx, t.Maker.String())
	if err != nil || !ok {
		return false, authz.ErrForbidden
	}
	return staff == maker, nil
}

func (r *Relations) day(on value.Date) value.Date {
	if on.IsZero() {
		return value.Today(r.clock)
	}
	return on
}

// Bind installs the contract adapters once at application startup.
func (r *Relations) Bind(source interface {
	StaffDirectory
	RosterRelations
}) {
	r.staff = source
	r.roster = source
}

// Active requires a caller in the current unit. Only reads can use cached membership.
func (r *Relations) Active(ctx context.Context, read bool) (Access, error) {
	scope, subject, ok := caller(ctx)
	if !ok || (!read && !scope.Write) {
		return Access{}, authz.ErrForbidden
	}
	a, err := r.authz.access(ctx, subject, scope.Unit, true, read)
	if err != nil || !a.Member || (!read && a.ReadOnly) {
		return Access{}, authz.ErrForbidden
	}
	return a, nil
}

// caller is the signed-in subject and the one unit their request works in.
func caller(ctx context.Context) (tenancy.Scope, string, bool) {
	scope, ok := tenancy.From(ctx)
	subject, signed := tenancy.SubjectFrom(ctx)
	return scope, subject, ok && signed && scope.Unit != (value.ID{}) && scope.Subject == subject
}

// CurrentRoles skips the cache: money rules ask it who the caller is right now.
func (r *Relations) CurrentRoles(ctx context.Context) ([]domain.Role, error) {
	scope, subject, ok := caller(ctx)
	if !ok {
		return nil, authz.ErrForbidden
	}
	a, err := r.authz.access(ctx, subject, scope.Unit, true, false)
	if err != nil {
		return nil, err
	}
	if !a.Member || a.ReadOnly {
		return nil, authz.ErrForbidden
	}
	return a.Roles, nil
}

// CurrentStaff refuses a caller without a staff record. A lookup that fails is its own error, so nobody reads it as
// "this person has no record".
func (r *Relations) CurrentStaff(ctx context.Context) (value.ID, error) {
	a, err := r.Active(ctx, true)
	if err != nil || a.ReadOnly {
		return value.ID{}, authz.ErrForbidden
	}
	id, ok, err := r.callerStaff(ctx, true)
	if err != nil {
		return value.ID{}, err
	}
	if !ok {
		return value.ID{}, authz.ErrForbidden
	}
	return id, nil
}

func (r *Relations) ClassGroupsOf(ctx context.Context, staff value.ID) ([]value.ID, error) {
	if _, err := r.Active(ctx, true); err != nil {
		return nil, err
	}
	ids, err := r.groups(ctx, staff, r.day(value.Date{}), false)
	return slices.Clone(ids), err
}

// Holder checks a candidate without changing the caller's tenant or subject.
func (r *Relations) Holder(ctx context.Context, account, staff value.ID, keys []string, permission string, t Target) (bool, error) {
	if t.Maker != nil && *t.Maker == account && domain.ExcludesMaker(permission) {
		return false, nil
	}
	var roles []domain.Role
	for _, key := range keys {
		if role, ok := domain.ParseRole(key); ok {
			roles = append(roles, role)
		}
	}
	h, held := holdingOf(roles, permission)
	h.fresh = !domain.IsRead(permission)
	if !held || h.all {
		return h.all, nil
	}
	return r.matches(ctx, account, staff, h, t)
}

func (r *Relations) matches(ctx context.Context, account, staff value.ID, h holding, t Target) (bool, error) {
	on := r.day(t.On)
	for _, rel := range h.relations {
		switch rel {
		case domain.RelationCustody:
			if t.HolderStaff != nil && *t.HolderStaff == staff {
				return true, nil
			}
		case domain.RelationClass:
			group, ok, err := r.groupOf(ctx, t, on, h.fresh)
			if err != nil {
				return false, err
			}
			if ok {
				groups, err := r.groups(ctx, staff, on, h.fresh)
				if err != nil {
					return false, err
				}
				if slices.Contains(groups, group) {
					return true, nil
				}
			}
		case domain.RelationNone:
			if t.Maker != nil && *t.Maker == account {
				return true, nil
			}
		}
	}
	return false, nil
}
