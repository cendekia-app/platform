package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

type (
	// Counter is a stall with the names of its cashiers and what the school owes it.
	Counter struct {
		d.Stall
		Names []string // of the cashiers, in their order
		Owed  value.Rupiah
		Mine  bool // the caller sells here
	}
	// Buyer is what a cashier sees of a pupil: never the balance (FR-010).
	Buyer struct {
		Pupil
		Spendable value.Rupiah
	}
	// Receipt is a purchase with what the pupil can still use.
	Receipt struct {
		Movement d.Movement
		Buyer    Buyer
	}
	// Sales is what a stall sold.
	Sales struct {
		Items  []Kept
		Pupils map[value.ID]Pupil
		Staff  map[value.ID]string
		Today  value.Date
	}
)

// stallOf answers ErrNotFound for a stall that is not in use.
func stallOf(ctx context.Context, tx Session, id value.ID) (d.Stall, error) {
	all, err := tx.Stalls(ctx)
	if err != nil {
		return d.Stall{}, err
	}
	i := slices.IndexFunc(all, func(x d.Stall) bool { return x.ID == id && !x.Archived })
	if i < 0 {
		return d.Stall{}, d.ErrNotFound
	}
	return all[i], nil
}

// at answers ErrNotFound for a stall the caller has no task at (BR-007).
func (c Caller) at(s d.Stall) error {
	if c.All || c.Staff != (value.ID{}) && slices.Contains(s.Cashiers, c.Staff) {
		return nil
	}
	return d.ErrNotFound
}

// Counters lists the stalls in use: all of them, or those where the caller sells.
func (s *Service) Counters(ctx context.Context) ([]Counter, error) {
	me, err := s.School.Caller(ctx, ReadStalls)
	if err != nil {
		return nil, err
	}
	out, staff := []Counter{}, []value.ID{}
	if err := s.Store.Within(ctx, func(tx Session) error {
		all, err := tx.Stalls(ctx)
		if err != nil {
			return err
		}
		pots, err := tx.Pots(ctx)
		for _, x := range all {
			if !x.Archived && me.at(x) == nil {
				out = append(out, Counter{Stall: x, Owed: pots.Owed[x.ID], Mine: slices.Contains(x.Cashiers, me.Staff)})
				staff = append(staff, x.Cashiers...)
			}
		}
		return err
	}); err != nil {
		return nil, err
	}
	names, err := s.School.StaffNames(ctx, staff)
	for i, x := range out {
		for _, id := range x.Cashiers {
			out[i].Names = append(out[i].Names, names[id])
		}
	}
	return out, err
}

// Colleagues lists who can keep pocket money or sell at a stall. Whoever names them may not read the staff records.
func (s *Service) Colleagues(ctx context.Context) ([]Colleague, error) {
	me, err := s.School.Caller(ctx, ManageStalls)
	if err != nil {
		return nil, err
	}
	return s.School.Colleagues(ctx, me.Today)
}

// SaveStall adds a stall, or stores version x.Version+1 of one (FR-009).
func (s *Service) SaveStall(ctx context.Context, x d.Stall) (value.ID, error) {
	me, err := s.School.Caller(ctx, ManageStalls)
	if err != nil {
		return x.ID, err
	}
	for _, id := range x.Cashiers {
		if err := s.School.Works(ctx, id, me.Today); err != nil {
			return x.ID, err
		}
	}
	if err := s.outside(ctx, x); err != nil && !x.Archived {
		return x.ID, err
	}
	action := "canteen.stall.update"
	if x.Version == 0 {
		x.ID, action = value.NewID(), "canteen.stall.create"
	}
	x.Version++
	return x.ID, s.Store.Moving(ctx, func(tx Session) error {
		if x.Version > 1 {
			if _, err := stallOf(ctx, tx, x.ID); err != nil {
				return err
			}
		}
		if x.Archived {
			pots, err := tx.Pots(ctx)
			if err != nil {
				return err
			}
			if pots.Owed[x.ID] > 0 {
				return d.ErrOwed
			}
		}
		if err := tx.SaveStall(ctx, x); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "canteen.stall", ID: x.ID, Fields: map[string]any{"outside": x.Outside, "archived": x.Archived, "cashiers": len(x.Cashiers)}})
	})
}

// outside refuses a stall of an outside seller until the school may have one (BR-006).
func (s *Service) outside(ctx context.Context, x d.Stall) error {
	if !x.Outside {
		return nil
	}
	allowed, err := s.School.OutsideStalls(ctx)
	if err == nil && !allowed {
		err = d.ErrOutside
	}
	return err
}

// SaveMenu stores the menu of a stall at version x.Version+1 of the stall.
func (s *Service) SaveMenu(ctx context.Context, x d.Stall) error {
	me, err := s.School.Caller(ctx, SetMenu)
	if err != nil {
		return err
	}
	if err := d.CheckMenu(x.Menu); err != nil {
		return err
	}
	x.Version++
	return s.Store.Within(ctx, func(tx Session) error {
		before, err := stallOf(ctx, tx, x.ID)
		if err != nil {
			return err
		}
		if err := me.at(before); err != nil {
			return err
		}
		for i, item := range x.Menu {
			known := slices.ContainsFunc(before.Menu, func(b d.Item) bool { return b.ID == item.ID })
			if item.ID == (value.ID{}) {
				x.Menu[i].ID = value.NewID()
			} else if !known {
				return d.ErrNotFound
			}
		}
		if err := tx.SaveMenu(ctx, x); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "canteen.menu.update", Target: "canteen.stall", ID: x.ID, Fields: map[string]any{"items": len(x.Menu)}})
	})
}

// Buyers lists every pupil with a class for the cashiers of a stall, to go on without a connection (FR-013).
func (s *Service) Buyers(ctx context.Context, stall value.ID) ([]Buyer, error) {
	me, err := s.writer(ctx, SellAtStall)
	if err != nil {
		return nil, err
	}
	classes, err := s.School.Classes(ctx, me.Today)
	if err != nil {
		return nil, err
	}
	purses := make(map[value.ID]d.Purse, len(classes))
	if err := s.Store.Within(ctx, func(tx Session) error {
		if err := s.counter(ctx, tx, me, stall); err != nil {
			return err
		}
		rules, err := tx.Rules(ctx)
		if err != nil {
			return err
		}
		known, err := tx.Purses(ctx, me.Today)
		for id := range classes {
			if p, ok := known[id]; ok {
				purses[id] = p
			} else {
				purses[id] = d.Purse{School: rules.Limit}
			}
		}
		return err
	}); err != nil {
		return nil, err
	}
	rows, err := s.pupils(ctx, purses, classes)
	if err != nil {
		return nil, err
	}
	out := make([]Buyer, 0, len(rows))
	for _, r := range rows {
		if r.Active {
			out = append(out, Buyer{r.Pupil, r.Spendable()})
		}
	}
	return out, s.School.Seen(ctx, "listStallBuyers", "people.student", ids(rows))
}

// counter refuses who does not sell at the stall.
func (s *Service) counter(ctx context.Context, tx Session, me Caller, stall value.ID) error {
	x, err := stallOf(ctx, tx, stall)
	if err != nil {
		return err
	}
	return me.at(x)
}

// Scan finds the pupil of a card (FR-010).
func (s *Service) Scan(ctx context.Context, stall value.ID, code string) (Buyer, error) {
	me, err := s.writer(ctx, SellAtStall)
	if err != nil {
		return Buyer{}, err
	}
	var purses map[value.ID]d.Purse
	card := Card{}
	if err := s.Store.Within(ctx, func(tx Session) error {
		if err := s.counter(ctx, tx, me, stall); err != nil {
			return err
		}
		if card, err = s.School.Card(ctx, code); err != nil {
			return err
		}
		if card.Blocked {
			return d.ErrCardBlocked
		}
		purses, err = tx.Purses(ctx, me.Today, card.Student)
		return err
	}); err != nil {
		return Buyer{}, err
	}
	buyer, err := s.buyer(ctx, me, card.Student)
	buyer.Spendable = purses[card.Student].Spendable()
	return buyer, err
}

func (s *Service) buyer(ctx context.Context, me Caller, student value.ID) (Buyer, error) {
	known, err := s.School.PupilsByID(ctx, []value.ID{student})
	if err != nil {
		return Buyer{}, err
	}
	p := known[student]
	if !p.Active {
		return Buyer{}, d.ErrNotFound
	}
	classes, err := s.School.Classes(ctx, me.Today)
	p.Class = classes[student]
	return Buyer{Pupil: p}, err
}

// Sell records a purchase (FR-011, FR-013).
func (s *Service) Sell(ctx context.Context, c d.Cart, key string) (Receipt, bool, error) {
	me, err := s.writer(ctx, SellAtStall)
	if err != nil {
		return Receipt{}, false, err
	}
	out, replay := Receipt{}, false
	if out.Buyer, err = s.buyer(ctx, me, c.Student); err != nil {
		return out, false, err
	}
	err = s.Store.Moving(ctx, func(tx Session) error {
		stall, err := stallOf(ctx, tx, c.Stall)
		if err != nil {
			return err
		}
		if err := me.at(stall); err != nil {
			return err
		}
		if err := s.outside(ctx, stall); err != nil {
			return err
		}
		if before, err := tx.ByKey(ctx, key); err != nil {
			return err
		} else if len(before) > 0 {
			out.Movement, replay = before[0], true
			if !sameCart(before[0], c, me.Staff) {
				return d.ErrKeyReused
			}
		} else if out.Movement, err = sell(ctx, tx, stall, c, me, key); err != nil {
			return err
		}
		after, err := tx.Purses(ctx, me.Today, c.Student)
		out.Buyer.Spendable = after[c.Student].Spendable()
		return err
	})
	return out, replay, err
}

func sell(ctx context.Context, tx Session, stall d.Stall, c d.Cart, me Caller, key string) (d.Movement, error) {
	m, err := stall.Sell(c, me.At)
	if err != nil {
		return m, err
	}
	m.Key, m.Staff, m.Account, m.At = key, me.Staff, me.Account, me.At
	if !m.Late {
		purses, err := tx.Purses(ctx, m.Day, c.Student)
		if err != nil {
			return m, err
		}
		if !purses[c.Student].Allows(m.Counted) {
			return m, d.ErrLimit
		}
	}
	return m, post(ctx, tx, m)
}

// sameCart compares a purchase on record with a repeated request. The menu may have changed since, so only what the cashier
// sent counts. SoldAt may differ: a purchase whose answer got lost is sent again as one that waited.
func sameCart(m d.Movement, c d.Cart, staff value.ID) bool {
	if m.Kind != d.Sale || *m.Student != c.Student || *m.Stall != c.Stall || m.Staff != staff || m.Amount != c.Total {
		return false
	}
	want := make([]d.Pick, 0, len(m.Lines))
	var other value.Rupiah
	for _, l := range m.Lines {
		if l.Item == nil {
			other = l.Price
			continue
		}
		want = append(want, d.Pick{Item: *l.Item, Quantity: l.Quantity})
	}
	return other == c.Other && slices.Equal(want, c.Picks)
}

// Sales lists what a stall sold in the last 90 days.
func (s *Service) Sales(ctx context.Context, stall value.ID) (Sales, error) {
	me, err := s.School.Caller(ctx, ReadSales)
	if err != nil {
		return Sales{}, err
	}
	out := Sales{Today: me.Today}
	if err := s.Store.Within(ctx, func(tx Session) error {
		if err := s.counter(ctx, tx, me, stall); err != nil {
			return err
		}
		out.Items, err = tx.Movements(ctx, Wanted{Stall: &stall, Since: me.At.AddDate(0, 0, -daysShown)})
		return err
	}); err != nil {
		return out, err
	}
	var students, staff, seen []value.ID
	for _, m := range out.Items {
		seen, staff = append(seen, m.ID), append(staff, m.Staff)
		if m.Student != nil {
			students = append(students, *m.Student)
		}
	}
	if out.Pupils, err = s.School.PupilsByID(ctx, students); err != nil {
		return out, err
	}
	if out.Staff, err = s.School.StaffNames(ctx, staff); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "listStallSales", "canteen.movement", seen)
}

// TakeBack returns the money of a purchase on the day it was recorded, once (FR-012).
func (s *Service) TakeBack(ctx context.Context, sale value.ID) error {
	me, err := s.writer(ctx, SellAtStall)
	if err != nil {
		return err
	}
	return s.Store.Moving(ctx, func(tx Session) error {
		before, err := tx.Movement(ctx, sale)
		if err != nil {
			return err
		}
		if before.Kind != d.Sale {
			return d.ErrNotFound
		}
		if err := s.counter(ctx, tx, me, *before.Stall); err != nil {
			return err
		}
		if before.Returned {
			return d.ErrReturned
		}
		if value.DayOf(before.At) != me.Today {
			return d.ErrNotToday
		}
		m := before.Refund()
		m.Key, m.Staff, m.Account, m.At = m.ID.String(), me.Staff, me.Account, me.At
		return post(ctx, tx, m)
	})
}
