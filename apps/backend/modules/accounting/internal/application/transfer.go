package application

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// TransferView is a transfer as one of its two units sees it.
type TransferView struct {
	d.Transfer
	// Out tells whether this unit sent it.
	Out bool
	// Other is the unit on the other side.
	Other Unit
	// Pays names the contribution. Empty when the transfer pays none.
	Pays string
	// Waiting tells whether this unit has to act.
	Waiting bool
}

// TransferPage is part of the transfers of a unit.
type TransferPage struct {
	Items []TransferView
	More  bool
	// Units may receive money from this one.
	Units []Unit
}

// Transfers lists what a unit sent and received.
func (s *Service) Transfers(ctx context.Context, f TransferFilter) (TransferPage, error) {
	out := TransferPage{Items: []TransferView{}, Units: []Unit{}}
	me, units, err := s.among(ctx)
	if err != nil {
		return out, err
	}
	for _, u := range units {
		if u.ID != me.Unit {
			out.Units = append(out.Units, u)
		}
	}
	limit := f.Limit
	f.Limit++
	var rows []d.Transfer
	var asked []d.Contribution
	if err := s.Store.Transfers(ctx, false, func(tx Transfers) (err error) {
		rows, err = tx.Transfers(ctx, f)
		return err
	}); err != nil {
		return out, err
	}
	if err := s.Store.Contributions(ctx, false, func(tx Contributions) (err error) {
		asked, err = tx.Contributions(ctx)
		return err
	}); err != nil {
		return out, err
	}
	if len(rows) > limit {
		rows, out.More = rows[:limit], true
	}
	for _, t := range rows {
		out.Items = append(out.Items, view(t, me, units, asked))
	}
	return out, nil
}

// among reads who calls and the units of the foundation.
func (s *Service) among(ctx context.Context) (Person, map[value.ID]Unit, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return me, nil, err
	}
	if err := s.School.Joined(ctx); err != nil {
		return me, nil, err
	}
	units, err := s.Units.OfFoundation(ctx)
	return me, units, err
}

func view(t d.Transfer, me Person, units map[value.ID]Unit, asked []d.Contribution) TransferView {
	out := TransferView{Transfer: t, Out: t.From == me.Unit, Other: units[t.From], Waiting: t.Waits(me.Unit)}
	if out.Out {
		out.Other = units[t.To]
	}
	for _, c := range asked {
		if t.Pays != nil && t.Pays.Contribution == c.ID {
			out.Pays = c.Name
		}
	}
	return out
}

// SendTransfer records money that left for another unit, with the entry in the sender's books.
func (s *Service) SendTransfer(ctx context.Context, key string, text d.TransferText, from d.Purse) (TransferView, bool, error) {
	replay := false
	me, units, err := s.among(ctx)
	if err != nil {
		return TransferView{}, false, err
	}
	if _, known := units[text.To]; !known || text.To == me.Unit {
		return TransferView{}, false, &d.FieldError{Field: "body.toUnitId", Message: "Pilih lembaga lain di yayasan ini"}
	}
	t := d.Transfer{ID: value.NewID(), From: me.Unit, TransferText: text, State: d.Sent, Version: 1}
	var paid []d.Contribution
	err = s.Store.Transfers(ctx, true, func(tx Transfers) error {
		first, err := tx.Earlier(ctx, me.Account, key)
		if err == nil {
			replay = true
			t, paid, err = sentBefore(ctx, tx, first, text, from)
			return err
		}
		if !errors.Is(err, d.ErrNotFound) {
			return err
		}
		if text.Pays != nil {
			c, err := pays(ctx, tx, me, text)
			if err != nil {
				return err
			}
			paid = append(paid, c)
		}
		e, err := enter(ctx, tx, me, key, func(c d.Chart) (d.EntryText, error) { return text.Entry(c, from) })
		if err != nil {
			return err
		}
		t.SentEntry, t.Memo, t.Proof = e.ID, e.Memo, e.Proof
		if err := tx.AddTransfer(ctx, t); err != nil {
			return err
		}
		return tx.Record(ctx, transferChange("send", t))
	})
	return view(t, me, units, paid), replay, err
}

// sentBefore is the transfer of an earlier request with the same key, which must have asked for the same.
func sentBefore(ctx context.Context, tx Transfers, first d.Entry, text d.TransferText, from d.Purse) (d.Transfer, []d.Contribution, error) {
	t, err := tx.TransferOf(ctx, first.ID)
	paidFrom := slices.ContainsFunc(first.Lines, func(l d.EntryLine) bool { return l.Account == from.Account && l.Fund == from.Fund })
	if errors.Is(err, d.ErrNotFound) || err == nil && (!paidFrom || !t.Same(text)) {
		return t, nil, d.ErrKeyReused
	}
	if err != nil || t.Pays == nil {
		return t, nil, err
	}
	c, err := tx.HoldContribution(ctx, t.Pays.Contribution)
	return t, []d.Contribution{c}, err
}

// pays checks that the receiver asked for this month.
func pays(ctx context.Context, tx Transfers, me Person, t d.TransferText) (d.Contribution, error) {
	c, err := tx.HoldContribution(ctx, t.Pays.Contribution)
	if err != nil {
		return c, err
	}
	if c.School != me.Unit || c.Office != t.To || !c.Covers(t.Pays.Month) || t.Pays.Month.After(me.Today) {
		return c, &d.FieldError{Field: "body.month", Message: "Lembaga ini tidak meminta iuran untuk bulan ini"}
	}
	return c, nil
}

// enter checks an entry against the open books and posts it.
func enter(ctx context.Context, tx Journal, me Person, key string, text func(d.Chart) (d.EntryText, error)) (d.Entry, error) {
	e := d.Entry{ID: value.NewID()}
	b, err := tx.Book(ctx, Recording)
	if err != nil {
		return e, err
	}
	c, err := tx.Chart(ctx)
	if err != nil {
		return e, err
	}
	if e.EntryText, err = text(c); err != nil {
		return e, err
	}
	if e.EntryText, err = e.Check(b, c, me.Today); err != nil {
		return e, err
	}
	return e, post(ctx, tx, me, "accounting.entry.create", &e, key)
}

func transferChange(done string, t d.Transfer) Change {
	return Change{Action: "accounting.transfer." + done, Target: "accounting.transfer", ID: t.ID, Fields: map[string]any{"state": string(t.State)}}
}

// answer changes a transfer at the version the caller read.
func (s *Service) answer(ctx context.Context, id value.ID, read int32, done string, fn func(Transfers, Person, *d.Transfer) error) (TransferView, error) {
	me, units, err := s.among(ctx)
	if err != nil {
		return TransferView{}, err
	}
	var t d.Transfer
	var asked []d.Contribution
	err = s.Store.Transfers(ctx, true, func(tx Transfers) error {
		if t, err = tx.Transfer(ctx, id); err != nil {
			return err
		}
		if err := atVersion(t.Version, read); err != nil {
			return err
		}
		if t.Pays != nil {
			c, err := tx.HoldContribution(ctx, t.Pays.Contribution)
			if err != nil {
				return err
			}
			asked = append(asked, c)
		}
		if err := fn(tx, me, &t); err != nil {
			return err
		}
		if err := tx.SaveTransfer(ctx, t); err != nil {
			return err
		}
		return tx.Record(ctx, transferChange(done, t))
	})
	return view(t, me, units, asked), err
}

// answerKey numbers the entries of one transfer, which may be received, taken back and received again.
func answerKey(done string, t d.Transfer) string {
	return fmt.Sprintf("%s:%s:%d", done, t.ID, t.Version)
}

// ReceiveTransfer puts the money in the receiver's books.
func (s *Service) ReceiveTransfer(ctx context.Context, id value.ID, read int32, into d.Purse, day value.Date) (TransferView, error) {
	return s.answer(ctx, id, read, "receive", func(tx Transfers, me Person, t *d.Transfer) error {
		if t.To != me.Unit {
			return d.ErrTransferMoved
		}
		e, err := enter(ctx, tx, me, answerKey("receive", *t), func(c d.Chart) (d.EntryText, error) { return t.Receive(c, into, day) })
		t.ReceivedEntry = &e.ID
		return err
	})
}

// RefuseTransfer tells the sender why the money is not received.
func (s *Service) RefuseTransfer(ctx context.Context, id value.ID, read int32, reason string) (TransferView, error) {
	return s.answer(ctx, id, read, "refuse", func(_ Transfers, me Person, t *d.Transfer) error {
		if t.To != me.Unit {
			return d.ErrTransferMoved
		}
		return t.Refuse(reason)
	})
}

// TakeBackTransfer undoes what the caller's unit did, with the mirror of its entry.
func (s *Service) TakeBackTransfer(ctx context.Context, id value.ID, read int32, reason string) (TransferView, error) {
	return s.answer(ctx, id, read, "take_back", func(tx Transfers, me Person, t *d.Transfer) error {
		entry, err := t.TakeBack(me.Unit)
		if err != nil || entry == nil {
			return err
		}
		b, err := tx.Book(ctx, Recording)
		if err != nil {
			return err
		}
		old, err := tx.Entry(ctx, *entry)
		if err != nil {
			return err
		}
		mirror, err := old.Mirror(b, me.Today, reason)
		if err != nil {
			return err
		}
		return post(ctx, tx, me, "accounting.entry.reverse", &mirror, answerKey("take-back", *t))
	})
}
