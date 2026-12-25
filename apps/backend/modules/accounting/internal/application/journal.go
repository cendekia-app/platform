package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// EntryPage is part of the journal.
type EntryPage struct {
	Items []d.Entry
	More  bool
}

// read runs fn on the open books with their chart.
func (s *Service) read(ctx context.Context, fn func(Budgets, d.Book, d.Chart) error) error {
	if _, err := s.School.Caller(ctx); err != nil {
		return err
	}
	return s.Store.Budgets(ctx, false, func(tx Budgets) error {
		b, err := tx.Book(ctx, Reading)
		if err != nil {
			return err
		}
		c, err := tx.Chart(ctx)
		if err != nil {
			return err
		}
		return fn(tx, b, c)
	})
}

// Entries lists what the school recorded itself, newest first.
func (s *Service) Entries(ctx context.Context, f EntryFilter) (EntryPage, error) {
	var out EntryPage
	limit := f.Limit
	f.Limit++
	err := s.read(ctx, func(tx Budgets, b d.Book, _ d.Chart) (err error) {
		// The opening balance stands on the day before and belongs to the first month.
		if f.From == b.Since {
			f.From = b.OpeningDay()
		}
		out.Items, err = tx.Entries(ctx, f)
		return err
	})
	if len(out.Items) > limit {
		out.Items, out.More = out.Items[:limit], true
	}
	return out, err
}

// record writes an entry while the month cannot close.
func (s *Service) record(ctx context.Context, action string, make func(Person, Journal, d.Book, d.Chart) (d.Entry, string, error)) (d.Entry, bool, error) {
	var e d.Entry
	replay := false
	me, err := s.School.Caller(ctx)
	if err != nil {
		return e, false, err
	}
	err = s.Store.Journal(ctx, true, func(tx Journal) error {
		b, err := tx.Book(ctx, Recording)
		if err != nil {
			return err
		}
		c, err := tx.Chart(ctx)
		if err != nil {
			return err
		}
		var key string
		if e, key, err = make(me, tx, b, c); err != nil || e.Number != "" {
			replay = err == nil
			return err
		}
		return post(ctx, tx, me, action, &e, key)
	})
	return e, replay, err
}

// post gives an entry its number and writes it.
func post(ctx context.Context, tx Journal, me Person, action string, e *d.Entry, key string) (err error) {
	e.By = me.Account
	if e.Number, err = tx.Number(ctx, e.Day); err != nil {
		return err
	}
	if err := tx.AddEntry(ctx, *e, key); err != nil {
		return err
	}
	return tx.Record(ctx, Change{Action: action, Target: "accounting.entry", ID: e.ID, Fields: map[string]any{"number": e.Number, "day": e.Day.String()}})
}

// AddEntry records an entry and gives it the next number.
func (s *Service) AddEntry(ctx context.Context, key string, t d.EntryText) (d.Entry, bool, error) {
	return s.record(ctx, "accounting.entry.create", func(me Person, tx Journal, b d.Book, c d.Chart) (d.Entry, string, error) {
		first, err := tx.Earlier(ctx, me.Account, key)
		if err == nil {
			if !first.Same(t) {
				return first, key, d.ErrKeyReused
			}
			return first, key, nil
		}
		if !errors.Is(err, d.ErrNotFound) {
			return first, key, err
		}
		e := d.Entry{ID: value.NewID()}
		if e.EntryText, err = t.Check(b, c, me.Today); err != nil {
			return e, key, err
		}
		if t.Opening {
			has, err := tx.HasOpening(ctx)
			if err != nil {
				return e, key, err
			}
			if has {
				return e, key, d.ErrOpeningExists
			}
		}
		return e, key, nil
	})
}

// ReverseEntry cancels an entry with its mirror.
func (s *Service) ReverseEntry(ctx context.Context, key string, id value.ID, reason string) (d.Entry, bool, error) {
	return s.record(ctx, "accounting.entry.reverse", func(me Person, tx Journal, b d.Book, _ d.Chart) (d.Entry, string, error) {
		first, err := tx.Earlier(ctx, me.Account, key)
		if err == nil {
			if first.Reverses == nil || *first.Reverses != id {
				return first, key, d.ErrKeyReused
			}
			return first, key, nil
		}
		if !errors.Is(err, d.ErrNotFound) {
			return first, key, err
		}
		old, err := tx.Entry(ctx, id)
		if err != nil {
			return old, key, err
		}
		if linked, err := tx.OfTransfer(ctx, id); err != nil || linked {
			return old, key, errors.Join(err, d.ErrTransferEntry)
		}
		e, err := old.Mirror(b, me.Today, reason)
		return e, key, err
	})
}

// FinanceEntry is one day of one kind of transaction in finance, as the books show it.
type FinanceEntry struct {
	Day    value.Date
	Source string
	Lines  []d.EntryLine
}

// FinanceEntries shows what finance posted between two days of the books.
func (s *Service) FinanceEntries(ctx context.Context, from, to value.Date) ([]FinanceEntry, error) {
	var out []FinanceEntry
	err := s.read(ctx, func(_ Budgets, b d.Book, c d.Chart) error {
		from, to, err := b.Period(from, to)
		if err != nil {
			return err
		}
		sums, err := s.Finance.Sums(ctx, from, to)
		if err != nil {
			return err
		}
		for _, sum := range sums {
			if sum.Day.Before(from) || sum.Amount == 0 {
				continue
			}
			a, ok := c.Holder(sum.Kind)
			if !ok {
				return d.ErrUnavailable
			}
			i := slices.IndexFunc(out, func(e FinanceEntry) bool { return e.Day == sum.Day && e.Source == sum.Source })
			if i < 0 {
				out, i = append(out, FinanceEntry{Day: sum.Day, Source: sum.Source}), len(out)
			}
			out[i].Lines = add(out[i].Lines, d.EntryLine{Account: a.ID, Fund: c.General(), Amount: sum.Amount})
		}
		return nil
	})
	return out, err
}

// add merges a line into the one on the same account.
func add(lines []d.EntryLine, l d.EntryLine) []d.EntryLine {
	for i := range lines {
		if lines[i].Account == l.Account {
			lines[i].Amount += l.Amount
			return lines
		}
	}
	return append(lines, l)
}

// LedgerRow is one line on an account with the balance after it. Entry is nil for what finance posted.
type LedgerRow struct {
	Day             value.Date
	Entry           *value.ID
	Number, Memo    string
	Source          string
	Amount, Balance value.Rupiah
}

// Ledger is an account over a period. Amounts are debits when positive, balances on the normal side of the account.
type Ledger struct {
	Account    d.Account
	From, To   value.Date
	Start, End value.Rupiah
	Rows       []LedgerRow
}

// Ledger reads an account between two days.
func (s *Service) Ledger(ctx context.Context, account value.ID, from, to value.Date) (Ledger, error) {
	out := Ledger{}
	err := s.read(ctx, func(tx Budgets, b d.Book, c d.Chart) (err error) {
		var ok bool
		if out.Account, ok = c.Account(account); !ok {
			return d.ErrNotFound
		}
		if out.From, out.To, err = b.Period(from, to); err != nil {
			return err
		}
		year := b.YearStart(out.From)
		own, err := tx.Movements(ctx, year, out.To)
		if err != nil {
			return err
		}
		for _, m := range own {
			if m.Account == account && m.Day.Before(out.From) && out.counts(m.Day, year) {
				out.Start += m.Amount
			}
		}
		sums, err := s.Finance.Sums(ctx, year, out.To)
		if err != nil {
			return err
		}
		out.financeRows(sums, year)
		rows, err := tx.AccountRows(ctx, account, out.From, out.To)
		if err != nil {
			return err
		}
		for _, r := range rows {
			out.Rows = append(out.Rows, LedgerRow{Day: r.Day, Entry: &r.Entry, Number: r.Number, Memo: r.Memo, Amount: r.Amount})
		}
		out.run()
		return nil
	})
	return out, err
}

// counts tells whether a day belongs to the balance: income and expenses start every year from nothing.
func (l *Ledger) counts(day, year value.Date) bool {
	return !l.Account.Line.Kind().Planned() || !day.Before(year)
}

func (l *Ledger) financeRows(sums []FinanceSum, year value.Date) {
	for _, sum := range sums {
		switch {
		case !slices.Contains(l.Account.Filled, sum.Kind), !l.counts(sum.Day, year):
		case sum.Day.Before(l.From):
			l.Start += sum.Amount
		default:
			i := slices.IndexFunc(l.Rows, func(r LedgerRow) bool { return r.Day == sum.Day && r.Source == sum.Source })
			if i < 0 {
				l.Rows, i = append(l.Rows, LedgerRow{Day: sum.Day, Source: sum.Source}), len(l.Rows)
			}
			l.Rows[i].Amount += sum.Amount
		}
	}
	l.Rows = slices.DeleteFunc(l.Rows, func(r LedgerRow) bool { return r.Amount == 0 })
}

// run puts the rows in order of their day and works out the balance after each.
func (l *Ledger) run() {
	slices.SortStableFunc(l.Rows, func(a, b LedgerRow) int {
		switch {
		case a.Day.Before(b.Day):
			return -1
		case a.Day.After(b.Day):
			return 1
		}
		return 0
	})
	sign := value.Rupiah(1)
	if !l.Account.Line.Kind().Debit() {
		sign = -1
	}
	l.Start *= sign
	l.End = l.Start
	for i := range l.Rows {
		l.End += sign * l.Rows[i].Amount
		l.Rows[i].Balance = l.End
	}
}
