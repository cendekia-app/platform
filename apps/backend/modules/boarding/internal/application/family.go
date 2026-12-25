package application

import (
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

// familyDaysShown is how far back a guardian reads leaves and health visits (FR-017).
const familyDaysShown = 90

// Parent is the guardian or pupil of a family request and the child it names.
type Parent struct {
	Account, Guardian, Child value.ID
	At                       time.Time
	Today                    value.Date
}

// FamilySchool answers what a family's request needs from other modules.
type FamilySchool interface {
	// Open refuses a unit without the flags of the permission.
	Open(ctx context.Context, permission string) (Parent, error)
	Seen(ctx context.Context, operation string) error
}

// Bed is where the child sleeps.
type Bed struct{ Dormitory, Room string }

// FamilyStore reads and writes through the family's own database role, for the child of the request.
type FamilyStore interface {
	// Bed is nil for a child without a room.
	Bed(ctx context.Context) (*Bed, error)
	// Holidays lists the ones ahead or running for the child's dormitory, the next one first.
	Holidays(ctx context.Context, at time.Time) ([]d.Holiday, error)
	ChildVisits(ctx context.Context, since time.Time) ([]d.Visit, error)
	WithinFamily(ctx context.Context, fn func(FamilySession) error) error
}

type FamilySession interface {
	Recorder
	LeaveSession
}

// Family serves guardians and pupils.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// Stay is where the child sleeps, and when everybody of that dormitory goes home (FR-017, FR-020).
type Stay struct {
	Bed      *Bed
	Holidays []d.Holiday
}

func (f *Family) Stay(ctx context.Context) (Stay, error) {
	me, err := f.School.Open(ctx, ReadDormitory)
	if err != nil {
		return Stay{}, err
	}
	var out Stay
	if out.Bed, err = f.Store.Bed(ctx); err != nil {
		return out, err
	}
	if out.Holidays, err = f.Store.Holidays(ctx, me.At); err != nil {
		return out, err
	}
	return out, f.School.Seen(ctx, "getChildBoarding")
}

// Pickup names who fetches the child for a holiday, in place of whoever was named before (FR-020).
func (f *Family) Pickup(ctx context.Context, holiday value.ID, company string, companion d.Companion) error {
	me, err := f.School.Open(ctx, AskLeave)
	if err != nil {
		return err
	}
	holidays, err := f.Store.Holidays(ctx, me.At)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(holidays, func(h d.Holiday) bool { return h.ID == holiday })
	if i < 0 {
		return d.ErrNotFound
	}
	l, err := holidays[i].Leave(d.Leave{Student: me.Child, Guardian: &me.Guardian, Via: d.ViaPortal, Company: company, Companion: companion}).Accompanied()
	if err != nil {
		return err
	}
	return f.Store.WithinFamily(ctx, func(tx FamilySession) error {
		_, _, err := replacePickup(ctx, tx, l, me.Account, Caller{At: me.At, Today: me.Today}, value.NewID().String())
		return err
	})
}

// ChildLeaves is what a guardian reads about the leaves of the child.
type ChildLeaves struct {
	Me    Parent
	Items []d.Leave
}

func (f *Family) Leaves(ctx context.Context) (ChildLeaves, error) {
	me, err := f.School.Open(ctx, ReadLeave)
	if err != nil {
		return ChildLeaves{}, err
	}
	out := ChildLeaves{Me: me}
	if err := f.Store.WithinFamily(ctx, func(tx FamilySession) (err error) {
		out.Items, err = tx.Leaves(ctx, me.At.AddDate(0, 0, -familyDaysShown))
		return err
	}); err != nil {
		return out, err
	}
	return out, f.School.Seen(ctx, "listChildLeaves")
}

// Ask sends a request in the guardian's own name (FR-005).
func (f *Family) Ask(ctx context.Context, l d.Leave, key string) (Parent, d.Leave, bool, error) {
	me, err := f.School.Open(ctx, AskLeave)
	if err != nil {
		return me, l, false, err
	}
	if l.Company == d.WithStaff {
		return me, l, false, &d.FieldError{Field: "body.company", Message: "Pilih siapa yang pergi bersama murid"}
	}
	if l, err = l.Clean(me.At, me.Today); err != nil {
		return me, l, false, err
	}
	l.Student, l.Guardian, l.Via, l.State = me.Child, &me.Guardian, d.ViaPortal, d.Asked
	bed, err := f.Store.Bed(ctx)
	if err != nil {
		return me, l, false, err
	}
	if bed == nil {
		return me, l, false, d.ErrNotResident
	}
	replay := false
	err = f.Store.WithinFamily(ctx, func(tx FamilySession) (err error) {
		l, replay, err = addLeave(ctx, tx, l, me.Account, Caller{At: me.At, Today: me.Today}, key)
		return err
	})
	return me, l, replay, err
}

// Cancel takes back a leave nobody used, whichever guardian asked for it (FR-012).
func (f *Family) Cancel(ctx context.Context, id value.ID) error {
	me, err := f.School.Open(ctx, CancelLeave)
	if err != nil {
		return err
	}
	return f.Store.WithinFamily(ctx, func(tx FamilySession) error {
		l, err := tx.Leave(ctx, id)
		if err != nil {
			return err
		}
		if err := in(me.At, l, d.Asked, d.Approved); err != nil {
			return err
		}
		return moveLeave(ctx, tx, l, Mark{To: d.Cancelled, By: me.Account, At: me.At})
	})
}

func (f *Family) Visits(ctx context.Context) ([]d.Visit, error) {
	me, err := f.School.Open(ctx, ReadHealth)
	if err != nil {
		return nil, err
	}
	out, err := f.Store.ChildVisits(ctx, me.At.AddDate(0, 0, -familyDaysShown))
	if err != nil {
		return nil, err
	}
	return out, f.School.Seen(ctx, "listChildHealthVisits")
}
