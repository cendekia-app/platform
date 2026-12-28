package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// Overview is the calendar and chart of the books. Book is nil before they open.
type Overview struct {
	Book *d.Book
	d.Chart
	Today value.Date
}

// Books reads the calendar and the chart.
func (s *Service) Books(ctx context.Context) (Overview, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return Overview{}, err
	}
	out := Overview{Today: me.Today}
	err = s.Store.Setup(ctx, false, func(tx Setup) error {
		b, err := tx.Book(ctx, Reading)
		if errors.Is(err, d.ErrBooksMissing) {
			return nil
		}
		if err != nil {
			return err
		}
		out.Book = &b
		out.Chart, err = tx.Chart(ctx)
		return err
	})
	return out, err
}

// OpenBooks starts the books with the default chart.
func (s *Service) OpenBooks(ctx context.Context, key string, firstMonth int32, since value.Date) (Overview, bool, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return Overview{}, false, err
	}
	b, err := d.NewBook(firstMonth, since, me.Today)
	if err != nil {
		return Overview{}, false, err
	}
	added := false
	if err := s.Store.Setup(ctx, true, func(tx Setup) (err error) {
		if added, err = tx.OpenBook(ctx, b, d.DefaultChart(), key); err != nil || !added {
			return err
		}
		return tx.Record(ctx, Change{Action: "accounting.book.open", Target: "accounting.book", ID: me.Unit, Fields: map[string]any{"since": since.String()}})
	}); err != nil {
		return Overview{}, false, err
	}
	out, err := s.Books(ctx)
	return out, !added, err
}

// changed runs a change of the chart inside the open books.
func (s *Service) changed(ctx context.Context, fn func(Setup, d.Chart) error) error {
	if _, err := s.School.Caller(ctx); err != nil {
		return err
	}
	return s.Store.Setup(ctx, true, func(tx Setup) error {
		if _, err := tx.Book(ctx, Recording); err != nil {
			return err
		}
		c, err := tx.Chart(ctx)
		if err != nil {
			return err
		}
		return fn(tx, c)
	})
}

// AddAccount adds an account to the chart.
func (s *Service) AddAccount(ctx context.Context, key string, t d.AccountText) (d.Account, bool, error) {
	a, replay := d.Account{ID: value.NewID(), Version: 1}, false
	var err error
	if a.AccountText, err = t.Clean(); err != nil {
		return a, false, err
	}
	err = s.changed(ctx, func(tx Setup, _ d.Chart) error {
		id, added, err := tx.AddAccount(ctx, a, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "accounting.account.create", Target: "accounting.account", ID: id, Fields: map[string]any{"line": string(a.Line)}})
		}
		// The first request may have added it after the chart was read.
		c, err := tx.Chart(ctx)
		if err != nil {
			return err
		}
		first, _ := c.Account(id)
		if first.Version == 1 && first.AccountText != a.AccountText {
			return d.ErrKeyReused
		}
		a, replay = first, true
		return nil
	})
	return a, replay, err
}

// SaveAccount renames, moves or archives an account.
func (s *Service) SaveAccount(ctx context.Context, id value.ID, version int32, t d.AccountText) (d.Account, error) {
	var a d.Account
	err := s.changed(ctx, func(tx Setup, c d.Chart) error {
		var ok bool
		if a, ok = c.Account(id); !ok {
			return d.ErrNotFound
		}
		if err := atVersion(a.Version, version); err != nil {
			return err
		}
		used, err := tx.AccountUsed(ctx, id)
		if err != nil {
			return err
		}
		if err := a.Change(t, used); err != nil {
			return err
		}
		if err := tx.SaveAccount(ctx, a); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "accounting.account.update", Target: "accounting.account", ID: id, Fields: map[string]any{"line": string(a.Line), "archived": a.Archived}})
	})
	return a, err
}

// AddFund adds money of one purpose.
func (s *Service) AddFund(ctx context.Context, key, name string, restricted bool) (d.Fund, bool, error) {
	f, replay := d.Fund{ID: value.NewID(), Restricted: restricted, Version: 1}, false
	var err error
	if f.FundText, err = (d.FundText{Name: name}).Clean(); err != nil {
		return f, false, err
	}
	err = s.changed(ctx, func(tx Setup, _ d.Chart) error {
		id, added, err := tx.AddFund(ctx, f, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "accounting.fund.create", Target: "accounting.fund", ID: id, Fields: map[string]any{"restricted": restricted}})
		}
		// The first request may have added it after the chart was read.
		c, err := tx.Chart(ctx)
		if err != nil {
			return err
		}
		first, _ := c.Fund(id)
		if first.Version == 1 && (first.Name != f.Name || first.Restricted != restricted) {
			return d.ErrKeyReused
		}
		f, replay = first, true
		return nil
	})
	return f, replay, err
}

// SaveFund renames or archives a fund.
func (s *Service) SaveFund(ctx context.Context, id value.ID, version int32, t d.FundText) (d.Fund, error) {
	var f d.Fund
	err := s.changed(ctx, func(tx Setup, c d.Chart) error {
		var ok bool
		if f, ok = c.Fund(id); !ok {
			return d.ErrNotFound
		}
		if err := atVersion(f.Version, version); err != nil {
			return err
		}
		if err := f.Change(t); err != nil {
			return err
		}
		if err := tx.SaveFund(ctx, f); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "accounting.fund.update", Target: "accounting.fund", ID: id, Fields: map[string]any{"archived": f.Archived}})
	})
	return f, err
}

// CloseMonth closes the month that ends on through.
func (s *Service) CloseMonth(ctx context.Context, version int32, through value.Date) (d.Book, error) {
	return s.turn(ctx, version, "accounting.month.close", func(me Person, b *d.Book) (map[string]any, error) {
		unlocked, err := s.Finance.FirstUnlocked(ctx, through)
		if err != nil {
			return nil, err
		}
		return map[string]any{"month": through.String()[:7]}, b.Close(through, me.Today, unlocked)
	})
}

// ReopenMonth opens the month that was closed last.
func (s *Service) ReopenMonth(ctx context.Context, version int32, reason string) (d.Book, error) {
	return s.turn(ctx, version, "accounting.month.reopen", func(_ Person, b *d.Book) (map[string]any, error) {
		was := b.ClosedThrough
		if err := b.Reopen(reason); err != nil {
			return nil, err
		}
		return map[string]any{"month": was.String()[:7]}, nil
	})
}

// turn moves the closing day while nobody records.
func (s *Service) turn(ctx context.Context, version int32, action string, step func(Person, *d.Book) (map[string]any, error)) (d.Book, error) {
	var b d.Book
	me, err := s.School.Caller(ctx)
	if err != nil {
		return b, err
	}
	err = s.Store.Setup(ctx, true, func(tx Setup) (err error) {
		if b, err = tx.Book(ctx, Closing); err != nil {
			return err
		}
		if err := atVersion(b.Version, version); err != nil {
			return err
		}
		fields, err := step(me, &b)
		if err != nil {
			return err
		}
		if err := tx.SaveBook(ctx, b); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "accounting.book", ID: me.Unit, Fields: fields})
	})
	return b, err
}
