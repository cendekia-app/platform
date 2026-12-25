package domain

import (
	"fmt"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	maxLines  = 100
	maxAmount = value.Rupiah(1_000_000_000_000)
)

// EntryLine moves an amount on an account. A debit is positive.
type EntryLine struct {
	Account, Fund value.ID
	Amount        value.Rupiah
}

// EntryText is what a person records.
type EntryText struct {
	Day         value.Date
	Memo, Proof string
	// Opening is the balance the school had when the books began. Its difference is worked out here.
	Opening bool
	Lines   []EntryLine
}

// Entry is one entry of the journal. It never changes; a mistake is cancelled by its mirror.
type Entry struct {
	ID     value.ID
	Number string
	EntryText
	Reverses   *value.ID
	ReversedBy *value.ID
	Reason     string
	By         value.ID
}

// Check returns the text as it is recorded, or the first rule it breaks.
func (t EntryText) Check(b Book, c Chart, today value.Date) (EntryText, error) {
	t.Memo, t.Proof = strings.TrimSpace(t.Memo), strings.TrimSpace(t.Proof)
	if t.Memo == "" {
		return t, &FieldError{"body.memo", "Isi keterangan"}
	}
	if t.Opening {
		t.Day = b.OpeningDay()
	}
	if err := t.onOpenDay(b, today); err != nil {
		return t, err
	}
	if err := t.checkLines(c); err != nil {
		return t, err
	}
	if t.Opening {
		return t.closeOpening(c)
	}
	return t, t.balanced(c)
}

func (t EntryText) onOpenDay(b Book, today value.Date) error {
	switch {
	case t.Opening && b.ClosedThrough != nil, !b.Open(t.Day):
		return ErrMonthClosed
	case t.Opening:
		return nil
	case t.Day.Before(b.Since):
		return &FieldError{"body.day", "Tanggal sebelum pembukuan dimulai"}
	case t.Day.After(today):
		return &FieldError{"body.day", "Tanggal belum terjadi"}
	}
	return nil
}

func (t EntryText) checkLines(c Chart) error {
	if len(t.Lines) == 0 || len(t.Lines) > maxLines {
		return &FieldError{"body.lines", fmt.Sprintf("Isi 1 sampai %d baris", maxLines)}
	}
	for i, l := range t.Lines {
		if err := t.checkLine(c, fmt.Sprintf("body.lines[%d]", i), l); err != nil {
			return err
		}
	}
	return nil
}

func (t EntryText) checkLine(c Chart, field string, l EntryLine) error {
	if err := t.checkAccount(c, field+".accountId", l.Account); err != nil {
		return err
	}
	if f, known := c.Fund(l.Fund); !known || f.Archived {
		return &FieldError{field + ".fundId", "Pilih dana yang masih dipakai"}
	}
	if l.Amount == 0 || l.Amount > maxAmount || l.Amount < -maxAmount {
		return &FieldError{field + ".amount", "Isi nominal"}
	}
	return nil
}

func (t EntryText) checkAccount(c Chart, field string, id value.ID) error {
	a, known := c.Account(id)
	switch {
	case !known || a.Archived:
		return &FieldError{field, "Pilih akun yang masih dipakai"}
	case a.Locked:
		return &FieldError{field, "Akun ini diisi otomatis dari Keuangan"}
	case t.Opening && (len(a.Filled) > 0 || a.Line.Kind().Planned() || a.Line == Release):
		return &FieldError{field, "Pilih kas, aset, atau utang yang tidak dicatat di Keuangan"}
	}
	return nil
}

// closeOpening adds what is left over in each fund to the opening net assets.
func (t EntryText) closeOpening(c Chart) (EntryText, error) {
	equity, ok := c.OpeningAccount()
	if !ok {
		return t, ErrUnavailable
	}
	rest := map[value.ID]value.Rupiah{}
	var funds []value.ID
	for _, l := range t.Lines {
		if !slices.Contains(funds, l.Fund) {
			funds = append(funds, l.Fund)
		}
		rest[l.Fund] += l.Amount
	}
	t.Lines = slices.Clone(t.Lines)
	for _, f := range funds {
		if rest[f] != 0 {
			t.Lines = append(t.Lines, EntryLine{Account: equity.ID, Fund: f, Amount: -rest[f]})
		}
	}
	return t, nil
}

func (t EntryText) balanced(c Chart) error {
	var all, released value.Rupiah
	for _, l := range t.Lines {
		all += l.Amount
		if a, _ := c.Account(l.Account); a.Line == Release {
			released += l.Amount
		}
	}
	if len(t.Lines) < 2 || all != 0 {
		return ErrUnbalanced
	}
	if released != 0 {
		return &FieldError{"body.lines", "Pelepasan pembatasan harus pindah dari satu dana ke dana lain"}
	}
	return nil
}

// Mirror is the entry that cancels this one on a day that is still open.
func (e Entry) Mirror(b Book, today value.Date, reason string) (Entry, error) {
	reason = strings.TrimSpace(reason)
	if e.Reverses != nil || e.ReversedBy != nil {
		return Entry{}, ErrReversed
	}
	if reason == "" {
		return Entry{}, &FieldError{"body.reason", "Isi alasan"}
	}
	out := Entry{ID: value.NewID(), EntryText: EntryText{Day: e.Day, Memo: e.Memo, Proof: e.Proof, Opening: e.Opening}, Reverses: &e.ID, Reason: reason}
	if !e.Opening && !b.Open(e.Day) {
		out.Day = today
	}
	if err := out.onOpenDay(b, today); err != nil {
		return Entry{}, err
	}
	for _, l := range e.Lines {
		l.Amount = -l.Amount
		out.Lines = append(out.Lines, l)
	}
	return out, nil
}

// Same tells whether an entry was recorded from this text. The opening entry has lines and a day the text leaves out.
func (e Entry) Same(t EntryText) bool {
	return e.Reverses == nil && e.Opening == t.Opening && (t.Opening || e.Day == t.Day) &&
		e.Memo == strings.TrimSpace(t.Memo) && e.Proof == strings.TrimSpace(t.Proof) &&
		len(e.Lines) >= len(t.Lines) && slices.Equal(e.Lines[:len(t.Lines)], t.Lines)
}
