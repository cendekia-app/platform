package application

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

// dayStarts is how much earlier a day starts in Jakarta than in UTC.
const dayStarts = 7 * time.Hour

func isNone(err error) bool { return errors.Is(err, d.ErrNotFound) }

type (
	// Saving is one member's part of a list.
	Saving struct {
		Member value.ID
		Amount value.Rupiah
	}
	// Savings is one kind of saving for several members.
	Savings struct {
		Kind, Via, Note string
		Entries         []Saving
	}
	// Payment is money of the cooperative itself: an expense, income, the use of a fund, or a move between pots.
	Payment struct {
		Kind, Via, Note string
		Amount          value.Rupiah
		From, Fund      *value.ID
	}
	// Pot is cash in somebody's hands.
	Pot struct {
		Staff  value.ID
		Name   string
		Amount value.Rupiah
	}
	// Till is where the money of the cooperative is.
	Till struct {
		Me                  value.ID
		Pots                []Pot
		Bank, Stock, Result value.Rupiah
		Funds               []Fund
		Movements           []Kept
		Staff               map[value.ID]string
	}
)

// Save records savings for members, or what they take out, all of them or none (FR-004, FR-005).
func (s *Service) Save(ctx context.Context, b Savings, key string) (bool, error) {
	me, err := s.writer(ctx, MoveMoney)
	if err != nil {
		return false, err
	}
	ms := make([]d.Movement, len(b.Entries))
	seen := make(map[value.ID]bool, len(b.Entries))
	for i, e := range b.Entries {
		if seen[e.Member] {
			return false, &d.EntryError{Index: i, Err: d.ErrNotFound}
		}
		seen[e.Member] = true
		m := me.movement(b.Kind, key, i+1)
		m.Member, m.Via, m.Note, m.Amount = &b.Entries[i].Member, b.Via, b.Note, e.Amount
		ms[i] = m
	}
	return s.once(ctx, me, key, sameAs(ms), func(tx Session) error {
		all, err := tx.Members(ctx)
		if err != nil {
			return err
		}
		for i, e := range b.Entries {
			if !slices.ContainsFunc(all, func(m Member) bool { return m.ID == e.Member && m.LeftOn == nil }) {
				return &d.EntryError{Index: i, Err: d.ErrNotFound}
			}
		}
		return post(ctx, tx, ms...)
	})
}

// between reports whether money only moves from one pot to another.
func (p Payment) between() bool {
	return p.Kind == d.Handover || p.Kind == d.FromBank || p.Kind == d.ToBank
}

// check refuses a payment that leaves out what its kind needs.
func (p Payment) check(me value.ID) error {
	if (p.Kind == d.Handover) != (p.From != nil) || p.From != nil && *p.From == me {
		return &d.FieldError{Field: "body.fromStaffId", Message: "Pilih dari siapa uangnya"}
	}
	if (p.Kind == d.FundUse) != (p.Fund != nil) {
		return &d.FieldError{Field: "body.fundId", Message: "Pilih dana yang dipakai"}
	}
	if p.between() {
		return nil
	}
	if p.Note == "" {
		return &d.FieldError{Field: "body.note", Message: "Tulis untuk apa uang ini"}
	}
	if p.Via == "" {
		return &d.FieldError{Field: "body.via", Message: "Pilih tunai atau rekening"}
	}
	return nil
}

// Pay records money of the cooperative itself (FR-006, FR-007, FR-020).
func (s *Service) Pay(ctx context.Context, p Payment, key string) (bool, error) {
	me, err := s.writer(ctx, MoveMoney)
	if err != nil {
		return false, err
	}
	if err := p.check(me.Staff); err != nil {
		return false, err
	}
	m := me.movement(p.Kind, key, 1)
	m.Amount, m.Note, m.From, m.Fund = p.Amount, p.Note, p.From, p.Fund
	if !p.between() {
		m.Via = p.Via
	}
	return s.once(ctx, me, key, sameAs([]d.Movement{m}), func(tx Session) error {
		if p.Fund != nil {
			funds, err := tx.Funds(ctx)
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(funds, func(f Fund) bool { return f.ID == *p.Fund }) {
				return d.ErrNotFound
			}
		}
		return post(ctx, tx, m)
	})
}

// ownKinds are movements that are about no member.
var ownKinds = []string{d.Goods, d.Count, d.Expense, d.Income, d.FundUse, d.Profit, d.Handover, d.FromBank, d.ToBank}

// Till shows where the money is and what it was used for lately (FR-021).
func (s *Service) Till(ctx context.Context) (Till, error) {
	var out Till
	var pots Pots
	var rules Rules
	if err := s.reading(ctx, func(me Caller, tx Session) (err error) {
		out.Me = me.Staff
		if rules, err = tx.Rules(ctx); err != nil {
			return err
		}
		if pots, err = tx.Pots(ctx); err != nil {
			return err
		}
		if out.Funds, err = tx.Funds(ctx); err != nil {
			return err
		}
		out.Movements, err = tx.Movements(ctx, Wanted{Kinds: ownKinds, Since: me.At.AddDate(0, 0, -daysShown)})
		return err
	}); err != nil {
		return out, err
	}
	out.Bank, out.Stock, out.Result = pots.Bank, pots.Stock, pots.Result
	for i, f := range out.Funds {
		out.Funds[i].Amount = pots.Funds[f.ID]
	}
	holders := slices.Clone(rules.Officers)
	for id, amount := range pots.Cash {
		if amount > 0 && !slices.Contains(holders, id) {
			holders = append(holders, id)
		}
	}
	names, err := s.School.StaffNames(ctx, append(recorders(out.Movements), holders...))
	if err != nil {
		return out, err
	}
	out.Staff = names
	for _, id := range holders {
		out.Pots = append(out.Pots, Pot{Staff: id, Name: names[id], Amount: pots.Cash[id]})
	}
	slices.SortFunc(out.Pots, func(a, b Pot) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Staff.String(), b.Staff.String()))
	})
	return out, s.School.Seen(ctx, "getCoopCash", "coop.movement", nil)
}
