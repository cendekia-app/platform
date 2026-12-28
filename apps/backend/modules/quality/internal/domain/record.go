package domain

import (
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// RecordText is money that came in or was spent.
type RecordText struct {
	Day    value.Date
	Amount value.Rupiah
	// Item is what the money was spent on. A receipt has none.
	Item  *value.ID
	Stage int32 // of a receipt: 1, 2, or 0 when the grant comes at once
	Party string
	Proof string
	Cash  bool
}

// Record is one line of the cash book. It never changes; a mistake is cancelled by its mirror.
type Record struct {
	ID value.ID
	RecordText
	Reverses, ReversedBy *value.ID
	Reason               string
	By                   value.ID
}

// Book is every record of a grant.
type Book []Record

func (b Book) sum(count func(Record) bool) value.Rupiah {
	var all value.Rupiah
	for _, r := range b {
		if count(r) {
			all += r.Amount
		}
	}
	return all
}

func (b Book) Received() value.Rupiah { return b.sum(func(r Record) bool { return r.Item == nil }) }
func (b Book) Spent() value.Rupiah    { return b.sum(func(r Record) bool { return r.Item != nil }) }
func (b Book) SpentOn(item value.ID) value.Rupiah {
	return b.sum(func(r Record) bool { return r.Item != nil && *r.Item == item })
}

// Sums are the totals of a book. First is what came in as the first payment.
type Sums struct{ Received, First, Spent value.Rupiah }

func (b Book) Sums() Sums {
	return Sums{b.Received(), b.sum(func(r Record) bool { return r.Item == nil && r.Stage == 1 }), b.Spent()}
}

func (b Book) Find(id value.ID) (Record, bool) {
	at := slices.IndexFunc(b, func(r Record) bool { return r.ID == id })
	if at < 0 {
		return Record{}, false
	}
	return b[at], true
}

// Uses tells whether anything was ever recorded on an item, cancelled or not.
func (b Book) Uses(item value.ID) bool {
	return slices.ContainsFunc(b, func(r Record) bool { return r.Item != nil && *r.Item == item })
}

// Left is the money the grant still holds.
func (g Grant) Left(b Book) value.Rupiah { return g.Carried + b.Received() - b.Spent() }

// Check returns the text as it is recorded, or the first rule it breaks.
func (t RecordText) Check(g Grant, b Book, today value.Date) (RecordText, error) {
	t.Party, t.Proof = strings.TrimSpace(t.Party), strings.TrimSpace(t.Proof)
	if err := onDay(t.Day, g.Year, today); err != nil {
		return t, err
	}
	if t.Amount < 1 || t.Amount > maxAmount {
		return t, &FieldError{"body.amount", "Isi nominal"}
	}
	if t.Item == nil {
		t.Party, t.Cash = "", false
		return t, nil
	}
	t.Stage = 0
	var err error
	if t.Party, err = words("body.party", t.Party, "Isi toko atau penerima"); err != nil {
		return t, err
	}
	if t.Proof, err = words("body.proof", t.Proof, "Isi nomor bukti"); err != nil {
		return t, err
	}
	item, known := g.Item(*t.Item)
	switch {
	case !g.Approved:
		return t, ErrDraft
	case !known:
		return t, &FieldError{"body.itemId", "Pilih kebutuhan dari rencana"}
	case b.SpentOn(item.ID)+t.Amount > item.Total():
		return t, ErrOverPlan
	case t.Amount > g.Left(b):
		return t, ErrShort
	}
	return t, nil
}

func onDay(on value.Date, year int32, today value.Date) error {
	if yearOf(on) != year {
		return &FieldError{"body.day", "Pilih tanggal di tahun bantuan ini"}
	}
	if on.After(today) {
		return &FieldError{"body.day", "Tanggal belum terjadi"}
	}
	return nil
}

// Mirror is the record that cancels this one on the same day.
func (r Record) Mirror(g Grant, b Book, reason string) (Record, error) {
	if r.Reverses != nil || r.ReversedBy != nil {
		return Record{}, ErrReversed
	}
	reason, err := words("body.reason", reason, "Isi alasan")
	if err != nil {
		return Record{}, err
	}
	if r.Item == nil && g.Left(b) < r.Amount {
		return Record{}, ErrShort
	}
	out := Record{ID: value.NewID(), RecordText: r.RecordText, Reverses: &r.ID, Reason: reason}
	out.Amount = -r.Amount
	return out, nil
}

// Same tells whether a record was written from this text.
func (r Record) Same(t RecordText) bool {
	same := (r.Item == nil) == (t.Item == nil) && (r.Item == nil || *r.Item == *t.Item)
	return same && r.Reverses == nil && r.Day == t.Day && r.Amount == t.Amount && (r.Item != nil || r.Stage == t.Stage) &&
		r.Proof == strings.TrimSpace(t.Proof) && (r.Item == nil || r.Party == strings.TrimSpace(t.Party) && r.Cash == t.Cash)
}
