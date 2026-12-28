// Package application runs a cooperative over the module's own store and the facts of other modules (spec 0071).
package application

import (
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

// Permissions open an operation. A task decides the rest: officers record, supervisors approve, and both read.
const (
	ReadRules         = "coop.rules.read"
	SetRules          = "coop.rules.update"
	ReadMine          = "coop.mine.read"
	ReadBook          = "coop.book.read"
	ManageMembers     = "coop.member.update"
	MoveMoney         = "coop.money.create"
	ManageStock       = "coop.stock.update"
	SellGoods         = "coop.sale.create"
	ChangeOrders      = "coop.order.update"
	AskCorrection     = "coop.correction.create"
	DecideCorrections = "coop.correction.approve"
	PrepareProfit     = "coop.profit.create"
	ApproveProfit     = "coop.profit.approve"
	ReadShop          = "coop.shop.read"
	OrderForChild     = "coop.order.create"
)

// daysShown is how far back movements are listed.
const daysShown = 90

type (
	// Caller is the signed-in person. All means the whole unit. Staff is zero without a staff record.
	Caller struct {
		Account, Staff, Unit value.ID
		At                   time.Time
		Today                value.Date
		All                  bool
	}
	// Pupil is one of the unit, also after leaving it. Class is empty without a place in one.
	Pupil struct {
		ID          value.ID
		Name, Class string
		Active      bool
	}
	// Colleague works at the unit.
	Colleague struct {
		ID   value.ID
		Name string
	}
)

// School answers what other modules know. It refuses a unit without the flag.
type School interface {
	Caller(ctx context.Context, permission string) (Caller, error)
	// SchoolGoods reports whether uniforms and textbooks are open (BR-008).
	SchoolGoods(ctx context.Context) (bool, error)
	// Classes names the class of every pupil who has a place in one on the day.
	Classes(ctx context.Context, on value.Date) (map[value.ID]string, error)
	// PupilsByID leaves out pupils of another unit. It knows no classes.
	PupilsByID(ctx context.Context, ids []value.ID) (map[value.ID]Pupil, error)
	// Works answers ErrNotFound for staff who do not work here on the day.
	Works(ctx context.Context, staff value.ID, on value.Date) error
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Colleagues lists who works here on the day, by name.
	Colleagues(ctx context.Context, on value.Date) ([]Colleague, error)
	// Seen logs who was read about; an unlogged read shows nothing.
	Seen(ctx context.Context, operation, target string, ids []value.ID) error
}

// Change is what a write leaves in the audit log. Fields never hold a name, a note or a reason.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type (
	// Rules are what the principal decided.
	Rules struct {
		Entry, Regular        value.Rupiah
		Version               int32
		Officers, Supervisors []value.ID
	}
	// Member joined the cooperative as staff or as a pupil.
	Member struct {
		ID             value.ID
		Number         int32
		Staff, Student *value.ID
		AgreedOn       *value.Date // the guardian of a pupil
		JoinedOn       value.Date
		LeftOn         *value.Date
		d.Savings
	}
	// Pots is all the cooperative has, and what of it has an owner.
	Pots struct {
		Bank, Stock, Result value.Rupiah
		Cash, Funds         map[value.ID]value.Rupiah
	}
	Fund struct {
		ID     value.ID
		Name   string
		Amount value.Rupiah
	}
	// Kept is a movement as it is on record.
	Kept struct {
		d.Movement
		Corrected string // the state of the last request, empty without one
	}
	// Wanted narrows a list of movements. A nil field does not narrow.
	Wanted struct {
		Member *value.ID
		Kinds  []string
		Since  time.Time
	}
	// Sums is what happened in a year, and what the cooperative had and owed at its end.
	Sums struct {
		Opening, Sales, Returned, Cost, Differences, Income, Expenses, Corrected, Divided value.Rupiah
		d.Savings
		Pots
	}
	// YearShare is what a member got of the profit of a year.
	YearShare struct {
		Year int32
		d.Share
		At time.Time
	}
)

type Store interface {
	// Within runs fn in one transaction of the unit.
	Within(ctx context.Context, fn func(Session) error) error
	// Moving is Within for one writer of money or goods at a time, so what fn reads is still true when it posts (NFR-001).
	Moving(ctx context.Context, fn func(Session) error) error
}

type Session interface {
	Record(ctx context.Context, c Change) error
	Members
	Money
	Shop
	Corrections
	Profit
}

type Members interface {
	Rules(ctx context.Context) (Rules, error)
	// SaveRules stores version r.Version over the one before it.
	SaveRules(ctx context.Context, r Rules, by value.ID, at time.Time) error
	// Members lists all of them by number with their savings, also who left.
	Members(ctx context.Context) ([]Member, error)
	// AddMember gives the next number. It answers ErrMember for somebody who is one.
	AddMember(ctx context.Context, m Member, by value.ID) (int32, error)
	EndMember(ctx context.Context, member value.ID, on value.Date, by value.ID) error
	SharesOf(ctx context.Context, member value.ID) ([]YearShare, error)
}

type Money interface {
	Pots(ctx context.Context) (Pots, error)
	Funds(ctx context.Context) ([]Fund, error)
	// Fund finds a fund by name, or opens it.
	Fund(ctx context.Context, name string) (value.ID, error)
	// ByKey lists what a request recorded before, in its order.
	ByKey(ctx context.Context, key string) ([]d.Movement, error)
	// Post records movements with their journals and goods, all or none. It answers an EntryError with ErrSavingsShort for a
	// member and ErrCashShort for a pot or fund that has too little.
	Post(ctx context.Context, ms []d.Movement) error
	// Undo reverses the journal of a movement.
	Undo(ctx context.Context, m d.Movement, c d.Correction) error
	// Movements lists the newest first, at most 1,000.
	Movements(ctx context.Context, w Wanted) ([]Kept, error)
	Movement(ctx context.Context, id value.ID) (Kept, error)
}

type Shop interface {
	// Products lists all of them by name with their sizes and shelves, archived ones included.
	Products(ctx context.Context) ([]d.Product, error)
	// SaveProduct stores version p.Version over the one before it. A size that is left out is archived.
	SaveProduct(ctx context.Context, p d.Product) error
	// Returns lists what came back of a sale.
	Returns(ctx context.Context, sale value.ID) ([]d.Line, error)
	// MovedAfter reports whether goods of a movement moved again after it.
	MovedAfter(ctx context.Context, m d.Movement) (bool, error)
	// Orders lists the open ones, and those that changed since.
	Orders(ctx context.Context, since time.Time) ([]d.Order, error)
	Order(ctx context.Context, id value.ID) (d.Order, error)
	// SetOrder answers ErrOrderChanged when the order is in none of the states.
	SetOrder(ctx context.Context, id value.ID, from []string, to, reason string, at time.Time) error
}

type Corrections interface {
	// AddCorrection answers ErrAsked when the movement has a request that waits or was approved.
	AddCorrection(ctx context.Context, c d.Correction) error
	Correction(ctx context.Context, id value.ID) (d.Correction, error)
	// Corrections lists those that wait and those that were decided since, newest first.
	Corrections(ctx context.Context, since time.Time) ([]d.Correction, error)
	// Decide answers ErrDecided when somebody was first.
	Decide(ctx context.Context, c d.Correction) error
}

type Profit interface {
	Sums(ctx context.Context, year int32) (Sums, error)
	// Bases holds an entry for every member of now (BR-005).
	Bases(ctx context.Context, year int32) ([]d.Base, error)
	// Division answers ErrNotFound for a year without one.
	Division(ctx context.Context, year int32) (d.Division, error)
	// SaveDivision replaces what was prepared before. It answers ErrDivided after an approval.
	SaveDivision(ctx context.Context, x d.Division) error
	ApproveDivision(ctx context.Context, x d.Division, movement value.ID) error
}

// Service is the cooperative for the people who work at the school.
type Service struct {
	Store  Store
	School School
}

// reads refuses who has no task. The principal reads everything (FR-021).
func (c Caller) reads(r Rules) error {
	if c.All || c.has(r.Officers) || c.has(r.Supervisors) {
		return nil
	}
	return d.ErrTaskOnly
}

// runs refuses who is no officer, the principal included.
func (c Caller) runs(r Rules) error {
	if c.has(r.Officers) {
		return nil
	}
	if err := c.reads(r); err != nil {
		return err
	}
	return d.ErrOfficerOnly
}

// watches refuses who does not approve.
func (c Caller) watches(r Rules) error {
	if c.All || c.has(r.Supervisors) {
		return nil
	}
	return d.ErrTaskOnly
}

func (c Caller) has(staff []value.ID) bool {
	return c.Staff != (value.ID{}) && slices.Contains(staff, c.Staff)
}

func (c Caller) movement(kind, key string, place int) d.Movement {
	return d.Movement{ID: value.NewID(), Kind: kind, Key: key, Place: int16(place), Day: c.Today, Staff: c.Staff, Account: c.Account, At: c.At} //nolint:gosec // at most 500
}

// reading opens the books for somebody with a task.
func (s *Service) reading(ctx context.Context, fn func(me Caller, tx Session) error) error {
	me, err := s.School.Caller(ctx, ReadBook)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.reads); err != nil {
			return err
		}
		return fn(me, tx)
	})
}

func (c Caller) may(ctx context.Context, tx Session, task func(Caller, Rules) error) error {
	r, err := tx.Rules(ctx)
	if err != nil {
		return err
	}
	return task(c, r)
}

// writer is Caller for somebody who puts their name under a record.
func (s *Service) writer(ctx context.Context, permission string) (Caller, error) {
	me, err := s.School.Caller(ctx, permission)
	if err == nil && me.Staff == (value.ID{}) {
		err = d.ErrNoStaff
	}
	return me, err
}

// once runs a write of an officer unless its key ran before. want is what the request asks for, to tell a repeat from a reused
// key; nil compares nothing.
func (s *Service) once(ctx context.Context, me Caller, key string, same func(before []d.Movement) bool, fn func(tx Session) error) (bool, error) {
	replay := false
	err := s.Store.Moving(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.runs); err != nil {
			return err
		}
		before, err := tx.ByKey(ctx, key)
		if err != nil {
			return err
		}
		if len(before) > 0 {
			if replay = same(before); !replay {
				return d.ErrKeyReused
			}
			return nil
		}
		return fn(tx)
	})
	return replay, err
}

func sameAs(want []d.Movement) func([]d.Movement) bool {
	return func(before []d.Movement) bool { return slices.EqualFunc(before, want, d.Movement.SameAs) }
}

// post writes movements and one line in the audit log for each.
func post(ctx context.Context, tx Session, ms ...d.Movement) error {
	if err := tx.Post(ctx, ms); err != nil {
		return err
	}
	for _, m := range ms {
		if err := tx.Record(ctx, Change{Action: "coop.movement." + m.Kind, Target: "coop.movement", ID: m.ID, Fields: map[string]any{"amount": m.Amount, "goods": len(m.Lines)}}); err != nil {
			return err
		}
	}
	return nil
}
