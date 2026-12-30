package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

// Parent is the guardian of a family request and the child it names.
type Parent struct {
	Account, Child value.ID
	At             time.Time
}

// FamilySchool answers what a guardian's request needs from other modules.
type FamilySchool interface {
	// Open refuses a unit without the flag, and a pupil's own account.
	Open(ctx context.Context) (Parent, error)
	SchoolGoods(ctx context.Context) (bool, error)
	Seen(ctx context.Context, operation string) error
}

type (
	// Membership is what the child saved. A child who is no member has none.
	Membership struct {
		Number   int32
		JoinedOn value.Date
		d.Savings
	}
	// ChildMovement is a movement as the guardian reads it: without who recorded it.
	ChildMovement struct {
		ID        value.ID
		Kind      string
		Amount    value.Rupiah
		Note      string
		At        time.Time
		Corrected bool
		Lines     []d.Line
	}
	// Offer is a size a guardian can order. InStock tells no number.
	Offer struct {
		ID      value.ID
		Label   string
		Price   value.Rupiah
		InStock bool
	}
	Offered struct {
		ID                value.ID
		Name, Kind, About string
		Offers            []Offer
	}
	// ChildCoop is everything the cooperative has for one child.
	ChildCoop struct {
		Member    *Membership
		Movements []ChildMovement
		Products  []Offered
		Orders    []d.Order
	}
)

// FamilyStore reads and writes through the family's own database role, for the child of the request.
type FamilyStore interface {
	ChildCoop(ctx context.Context, since time.Time, schoolwear bool) (ChildCoop, error)
	// PlaceOrder answers true when this order is there already, ErrKeyReused when it asked for something else, ErrManyOrders with
	// five open, and ErrNotFound for something that is not sold.
	PlaceOrder(ctx context.Context, p Parent, order value.ID, picks []d.Pick, schoolwear bool, c Change) (bool, error)
	// CancelOrder answers ErrOrderChanged for one that is ready, gone or somebody else's.
	CancelOrder(ctx context.Context, p Parent, order value.ID, c Change) error
}

// Family serves guardians.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// Coop shows a guardian the child's savings, purchases and orders, and what the shop sells (FR-015, FR-021).
func (f *Family) Coop(ctx context.Context) (ChildCoop, error) {
	me, err := f.School.Open(ctx)
	if err != nil {
		return ChildCoop{}, err
	}
	open, err := f.School.SchoolGoods(ctx)
	if err != nil {
		return ChildCoop{}, err
	}
	out, err := f.Store.ChildCoop(ctx, me.At.AddDate(0, 0, -daysShown), open)
	if err != nil {
		return out, err
	}
	return out, f.School.Seen(ctx, "getChildCoop")
}

// Order asks the shop to put something aside for the child. The key names the order, so a request sent again finds the first one.
func (f *Family) Order(ctx context.Context, picks []d.Pick, key string) (value.ID, bool, error) {
	me, err := f.School.Open(ctx)
	if err != nil {
		return value.ID{}, false, err
	}
	open, err := f.School.SchoolGoods(ctx)
	if err != nil {
		return value.ID{}, false, err
	}
	order := uuid.NewSHA1(me.Child, []byte(me.Account.String()+"/"+key))
	replay, err := f.Store.PlaceOrder(ctx, me, order, picks, open, Change{Action: "coop.order.placed", Target: "coop.order", ID: order, Fields: map[string]any{"lines": len(picks)}})
	return order, replay, err
}

// Cancel takes back an order nobody started on.
func (f *Family) Cancel(ctx context.Context, order value.ID) error {
	me, err := f.School.Open(ctx)
	if err != nil {
		return err
	}
	return f.Store.CancelOrder(ctx, me, order, Change{Action: "coop.order.cancelled", Target: "coop.order", ID: order, Fields: map[string]any{}})
}
