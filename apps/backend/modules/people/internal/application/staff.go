package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// Permissions the staff writes are audited under (spec 0005).
const (
	PermStaffCreate     = "people.staff.create"
	PermStaffUpdate     = "people.staff.update"
	PermAssignCreate    = "people.staff_assignment.create"
	PermAssignUpdate    = "people.staff_assignment.update"
	PermAssignEnd       = "people.staff_assignment.end"
	matchTokenLifetime  = 15 * time.Minute
	matchesPerHour      = 30
	matchTokenRandBytes = 24
)

// ErrRateLimited means the caller matched too many staff identifiers in the last hour (FR-054).
var ErrRateLimited = errors.New("people: too many staff matches")

// StaffQuery is one page of the unit's staff list (FR-056).
type StaffQuery struct {
	Q            string
	Position     string
	IncludeEnded bool
	After        string
	Limit        int32
	On           value.Date
}

// StaffMatchRow is one staff member of the foundation found by an exact identifier.
type StaffMatchRow struct {
	ID       value.ID
	FullName string
	Assigned bool // already has an assignment in the caller's unit
}

// StaffStore persists the staff of the caller's unit.
type StaffStore interface {
	// Get returns a staff member with the assignments of this unit, or domain.ErrNotFound when none is assigned here.
	Get(ctx context.Context, id value.ID) (domain.Staff, error)
	// List pages the unit's staff by name key then ID.
	List(ctx context.Context, q StaffQuery) (page []domain.Staff, next string, err error)
	// Write runs fn in one transaction scoped to the unit; fn's error rolls it back.
	Write(ctx context.Context, fn func(StaffWriter) error) error
}

// StaffWriter is the store inside StaffStore.Write.
type StaffWriter interface {
	Get(ctx context.Context, id value.ID) (domain.Staff, error)
	// OwnerOf returns the staff member of an assignment in this unit, or domain.ErrNotFound.
	OwnerOf(ctx context.Context, assignment value.ID) (value.ID, error)
	// Insert stores the staff member and the first assignment; domain.ErrStaffExists when an identifier is taken.
	Insert(ctx context.Context, s domain.Staff, nik *SealedNIK) error
	// Update stores the identity fields at the previous version; domain.ErrStaffExists when an identifier is taken.
	Update(ctx context.Context, s domain.Staff, previous int32, nik NIKChange) error
	// AddAssignment stores a new assignment; domain.ErrAssignmentExists on the unit's active-position index.
	AddAssignment(ctx context.Context, staff value.ID, a domain.StaffAssignment) error
	// SaveAssignment stores the position and end date at the previous version.
	SaveAssignment(ctx context.Context, a domain.StaffAssignment, previous int32) error
	Match(ctx context.Context, nikDigest []byte, nip, nuptk, email string) ([]StaffMatchRow, error)
	IssueMatch(ctx context.Context, subject string, staff value.ID, digest []byte, expires time.Time) error
	RedeemMatch(ctx context.Context, subject string, digest []byte, now time.Time) (value.ID, error)
	MatchesSince(ctx context.Context, subject string, since time.Time) (int, error)
	// Replay returns what an earlier request with key created, found false for a new key, or
	// domain.ErrIdempotencyKeyReused when the key belongs to a different request.
	Replay(ctx context.Context, key string, request []byte) (created value.ID, found bool, err error)
	// Remember records that key created id.
	Remember(ctx context.Context, key string, request []byte, id value.ID) error
	Audit(ctx context.Context, a AuditEntry) error
	Publish(ctx context.Context, e event.Event) error
}

// StaffEvents builds the staff outbox events (the module root knows the payload types).
type StaffEvents interface {
	AssignmentEnded(ctx context.Context, a domain.StaffAssignment, staff value.ID, left int32, at time.Time) (event.Event, error)
}

// Staff holds the staff use cases (FR-052 to FR-056).
type Staff struct {
	store  StaffStore
	sealer NIKSealer
	events StaffEvents
	clock  value.Clock
}

// NewStaff returns the staff use cases.
func NewStaff(store StaffStore, sealer NIKSealer, events StaffEvents, clock value.Clock) *Staff {
	return &Staff{store: store, sealer: sealer, events: events, clock: clock}
}

// Get returns a staff member of the unit.
func (u *Staff) Get(ctx context.Context, id value.ID) (domain.Staff, error) {
	return u.store.Get(ctx, id)
}

// List pages the unit's staff.
func (u *Staff) List(ctx context.Context, q StaffQuery) ([]domain.Staff, string, error) {
	q.On = value.Today(u.clock)
	q.Q = strings.TrimSpace(q.Q)
	return u.store.List(ctx, q)
}

// Create records the person for the foundation and the first assignment for the unit (FR-052, FR-053).
func (u *Staff) Create(ctx context.Context, key string, in domain.StaffInput) (domain.Staff, error) {
	s, nik, err := domain.NewStaff(in)
	if err != nil {
		return domain.Staff{}, err
	}
	var sealed *SealedNIK
	if nik != "" {
		v, err := u.sealer.Seal(ctx, s.ID, nik)
		if err != nil {
			return domain.Staff{}, fmt.Errorf("seal staff nik: %w", err)
		}
		sealed = &v
		s.NIKLastFour = v.LastFour
		in.NIK = hex.EncodeToString(v.Digest) // the fingerprint never holds a NIK
	}
	req, err := fingerprint(in)
	if err != nil {
		return domain.Staff{}, err
	}
	err = u.store.Write(ctx, func(w StaffWriter) error {
		if id, found, err := w.Replay(ctx, key, req); err != nil || found {
			if err == nil {
				s, err = w.Get(ctx, id)
			}
			return err
		}
		if err := w.Remember(ctx, key, req, s.ID); err != nil {
			return err
		}
		if err := w.Insert(ctx, s, sealed); err != nil {
			return err
		}
		return w.Audit(ctx, AuditEntry{Permission: PermStaffCreate, TargetID: s.ID, Changes: []domain.Change{{Field: "assignment.position", New: s.Assignments[0].Position}}})
	})
	if err != nil {
		return domain.Staff{}, fmt.Errorf("create staff: %w", err)
	}
	return s, nil
}

// Update edits the identity fields at the caller's version.
func (u *Staff) Update(ctx context.Context, id value.ID, p domain.StaffPatch, version int32) (domain.Staff, error) {
	var out domain.Staff
	err := u.store.Write(ctx, func(w StaffWriter) error {
		s, err := w.Get(ctx, id)
		if err != nil {
			return err
		}
		edit, err := s.Edit(p, version)
		if err != nil {
			return err
		}
		out = s
		if len(edit.Changes) == 0 {
			return nil
		}
		change := NIKChange{Changed: edit.NIKChanged}
		if edit.NIKChanged && edit.NewNIK != "" {
			v, err := u.sealer.Seal(ctx, s.ID, edit.NewNIK)
			if err != nil {
				return fmt.Errorf("seal staff nik: %w", err)
			}
			change.New = &v
		}
		if err := w.Update(ctx, s, version, change); err != nil {
			return err
		}
		return w.Audit(ctx, AuditEntry{Permission: PermStaffUpdate, TargetID: s.ID, Changes: edit.Changes})
	})
	if err != nil {
		return domain.Staff{}, fmt.Errorf("update staff: %w", err)
	}
	return out, nil
}

// Matched is what an operator learns from an exact match: a masked name and a short-lived token (FR-054).
type Matched struct {
	Token      string
	MaskedName string
	Assigned   bool
}

// MatchInput is exactly one identifier.
type MatchInput struct{ NIK, NIP, NUPTK, Email string }

// Match finds one staff member of the foundation by an exact identifier. The caller never sees the unmasked name or
// any other detail until they hold an assignment.
func (u *Staff) Match(ctx context.Context, subject string, in MatchInput) (Matched, error) {
	var digest []byte
	if in.NIK != "" {
		d, err := u.sealer.Digest(in.NIK)
		if err != nil {
			return Matched{}, fmt.Errorf("digest staff nik: %w", err)
		}
		digest = d
	}
	now := u.clock.Now()
	var out Matched
	err := u.store.Write(ctx, func(w StaffWriter) error {
		n, err := w.MatchesSince(ctx, subject, now.Add(-time.Hour))
		if err != nil {
			return err
		}
		if n >= matchesPerHour {
			return ErrRateLimited
		}
		rows, err := w.Match(ctx, digest, in.NIP, in.NUPTK, strings.ToLower(in.Email))
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return domain.ErrNoStaffMatch
		}
		raw := make([]byte, matchTokenRandBytes)
		if _, err := rand.Read(raw); err != nil {
			return fmt.Errorf("match token: %w", err)
		}
		out = Matched{Token: base64.RawURLEncoding.EncodeToString(raw), MaskedName: domain.MaskName(rows[0].FullName), Assigned: rows[0].Assigned}
		return w.IssueMatch(ctx, subject, rows[0].ID, tokenDigest(out.Token), now.Add(matchTokenLifetime))
	})
	if err != nil {
		return Matched{}, fmt.Errorf("match staff: %w", err)
	}
	return out, nil
}

// fingerprint binds an idempotency key to the request it first came with.
func fingerprint(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("staff request: %w", err)
	}
	sum := sha256.Sum256(b)
	return sum[:], nil
}

func tokenDigest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// AddAssignment gives a staff member visible in this unit, or found by a match token, a position (FR-055).
func (u *Staff) AddAssignment(ctx context.Context, key, subject string, staff *value.ID, token, position string, starts value.Date) (domain.StaffAssignment, error) {
	var out domain.StaffAssignment
	req, err := fingerprint([]any{staff, token, position, starts})
	if err != nil {
		return domain.StaffAssignment{}, err
	}
	err = u.store.Write(ctx, func(w StaffWriter) error {
		if id, found, err := w.Replay(ctx, key, req); err != nil || found {
			if err == nil {
				out, err = replayedAssignment(ctx, w, id)
			}
			return err
		}
		id, err := u.target(ctx, w, subject, staff, token)
		if err != nil {
			return err
		}
		s, err := w.Get(ctx, id)
		if errors.Is(err, domain.ErrNotFound) && token != "" {
			// A matched member of another unit has no visible assignment here yet: start from an empty set.
			s, err = domain.Staff{ID: id}, nil
		}
		if err != nil {
			return err
		}
		if out, err = s.AddAssignment(position, starts); err != nil {
			return err
		}
		if err := w.AddAssignment(ctx, id, out); err != nil {
			return err
		}
		if err := w.Remember(ctx, key, req, out.ID); err != nil {
			return err
		}
		return w.Audit(ctx, AuditEntry{Permission: PermAssignCreate, TargetID: id, Changes: []domain.Change{{Field: "assignment.position", New: out.Position}}})
	})
	if err != nil {
		return domain.StaffAssignment{}, fmt.Errorf("add assignment: %w", err)
	}
	return out, nil
}

// target is the staff member an assignment is for: the one a match token names, else the one visible in this unit.
func (u *Staff) target(ctx context.Context, w StaffWriter, subject string, staff *value.ID, token string) (value.ID, error) {
	switch {
	case token != "":
		id, err := w.RedeemMatch(ctx, subject, tokenDigest(token), u.clock.Now())
		return id, err
	case staff != nil:
		return *staff, nil
	}
	return value.ID{}, domain.ErrNotFound
}

// replayedAssignment is the assignment an earlier request with the same key created.
func replayedAssignment(ctx context.Context, w StaffWriter, id value.ID) (domain.StaffAssignment, error) {
	owner, err := w.OwnerOf(ctx, id)
	if err != nil {
		return domain.StaffAssignment{}, err
	}
	s, err := w.Get(ctx, owner)
	if err != nil {
		return domain.StaffAssignment{}, err
	}
	for _, a := range s.Assignments {
		if a.ID == id {
			return a, nil
		}
	}
	return domain.StaffAssignment{}, domain.ErrNotFound
}

// ChangePosition moves an active assignment to another position.
func (u *Staff) ChangePosition(ctx context.Context, assignment value.ID, version int32, position string) (domain.StaffAssignment, value.ID, error) {
	return u.edit(ctx, assignment, PermAssignUpdate, func(s domain.Staff) (domain.StaffAssignment, int32, error) {
		a, err := s.ChangePosition(assignment, version, position)
		return a, -1, err
	}, version)
}

// End closes an assignment on end and publishes people.staff_assignment_ended with the positions left (FR-055).
func (u *Staff) End(ctx context.Context, assignment value.ID, version int32, end value.Date) (domain.StaffAssignment, value.ID, error) {
	return u.edit(ctx, assignment, PermAssignEnd, func(s domain.Staff) (domain.StaffAssignment, int32, error) {
		return s.EndAssignment(assignment, version, end)
	}, version)
}

// edit runs one assignment change in a transaction; a left of -1 means the change publishes no event.
func (u *Staff) edit(ctx context.Context, assignment value.ID, perm string,
	apply func(domain.Staff) (domain.StaffAssignment, int32, error), version int32,
) (domain.StaffAssignment, value.ID, error) {
	var (
		out   domain.StaffAssignment
		owner value.ID
	)
	err := u.store.Write(ctx, func(w StaffWriter) error {
		var err error
		if owner, err = w.OwnerOf(ctx, assignment); err != nil {
			return err
		}
		s, err := w.Get(ctx, owner)
		if err != nil {
			return err
		}
		a, left, err := apply(s)
		if err != nil {
			return err
		}
		if err := w.SaveAssignment(ctx, a, version); err != nil {
			return err
		}
		if left >= 0 {
			e, err := u.events.AssignmentEnded(ctx, a, owner, left, u.clock.Now())
			if err != nil {
				return err
			}
			if err := w.Publish(ctx, e); err != nil {
				return err
			}
		}
		out = a
		return w.Audit(ctx, AuditEntry{Permission: perm, TargetID: owner, Changes: []domain.Change{{Field: "assignment.position", New: a.Position}}})
	})
	if err != nil {
		return domain.StaffAssignment{}, value.ID{}, fmt.Errorf("change assignment: %w", err)
	}
	return out, owner, nil
}
