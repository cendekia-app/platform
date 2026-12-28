package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// Parent is the guardian of a family request and the child it names.
type Parent struct {
	Account, Child value.ID
	At             time.Time
	Today          value.Date
}

// FamilySchool answers what a guardian's request needs from other modules.
type FamilySchool interface {
	// Open refuses a unit without the flag, and a pupil's own account.
	Open(ctx context.Context) (Parent, error)
	Seen(ctx context.Context, operation string) error
}

type (
	// ChildMovement is a movement as the guardian reads it: without who recorded it.
	ChildMovement struct {
		ID          value.ID
		Kind, Stall string
		Amount      value.Rupiah
		Note        string
		Late        bool
		Day         value.Date
		At          time.Time
		Corrected   bool
		Lines       []d.Line
	}
	// ChildPocket is the money of a guardian's child.
	ChildPocket struct {
		d.Purse
		Movements []ChildMovement
	}
)

// FamilyStore reads and writes through the family's own database role, for the child of the request.
type FamilyStore interface {
	ChildPocket(ctx context.Context, day value.Date, since time.Time) (ChildPocket, error)
	SaveChildLimit(ctx context.Context, p Parent, limit *value.Rupiah, c Change) error
}

// Family serves guardians.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// Pocket shows a guardian the child's money (FR-018).
func (f *Family) Pocket(ctx context.Context) (ChildPocket, error) {
	me, err := f.School.Open(ctx)
	if err != nil {
		return ChildPocket{}, err
	}
	out, err := f.Store.ChildPocket(ctx, me.Today, me.At.AddDate(0, 0, -daysShown))
	if err != nil {
		return out, err
	}
	return out, f.School.Seen(ctx, "getChildPocketMoney")
}

// SetLimit keeps the guardian's own limit (FR-003).
func (f *Family) SetLimit(ctx context.Context, limit *value.Rupiah) error {
	me, err := f.School.Open(ctx)
	if err != nil {
		return err
	}
	return f.Store.SaveChildLimit(ctx, me, limit, limitChange(me.Child, limit))
}
