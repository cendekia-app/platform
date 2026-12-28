package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
)

// BookPage is titles by name with whether the caller may change them.
type BookPage struct {
	Items   []Shelf
	More    bool
	CanEdit bool
}

// Books finds titles for anybody who works at the school. The operation asked for the right to read; the caller here is
// asked about changes.
func (s *Service) Books(ctx context.Context, f BookFilter) (BookPage, error) {
	me, err := s.School.Caller(ctx, writeBooks)
	if err != nil {
		return BookPage{}, err
	}
	out, limit := BookPage{CanEdit: me.runs()}, f.Limit
	f.Limit++
	if err := s.Store.Catalogue(ctx, false, func(tx Catalogue) (e error) {
		out.Items, e = tx.Books(ctx, f)
		return e
	}); err != nil {
		return BookPage{}, err
	}
	if out.More = len(out.Items) > limit; out.More {
		out.Items = out.Items[:limit]
	}
	return out, nil
}

// BookDetail is a title with its copies by code.
type BookDetail struct {
	d.Book
	Copies  []CopyState
	CanEdit bool
}

// Book reads one title.
func (s *Service) Book(ctx context.Context, id value.ID) (BookDetail, error) {
	me, err := s.School.Caller(ctx, writeBooks)
	if err != nil {
		return BookDetail{}, err
	}
	out := BookDetail{CanEdit: me.runs()}
	err = s.Store.Catalogue(ctx, false, func(tx Catalogue) (e error) {
		if out.Book, e = tx.Book(ctx, id, false); e == nil {
			out.Copies, e = tx.Copies(ctx, id)
		}
		return e
	})
	return out, err
}

// NewCopies says how a librarian adds copies: codes that are on the books already, or a number of new ones.
type NewCopies struct {
	Codes []string
	Count int32
}

// codes cleans what was typed, or asks for new codes.
func (n NewCopies) codes(ctx context.Context, tx Catalogue) ([]string, error) {
	if len(n.Codes) == 0 {
		if n.Count == 0 {
			return nil, nil
		}
		return tx.NextCodes(ctx, n.Count)
	}
	return n.typedCodes()
}

func (n NewCopies) typedCodes() ([]string, error) {
	out := make([]string, 0, len(n.Codes))
	for _, raw := range n.Codes {
		code, ok := d.Code(raw)
		if !ok {
			return nil, &d.FieldError{Field: "body.codes", Message: "Kode hanya berisi huruf, angka, titik, strip, dan garis miring"}
		}
		if slices.Contains(out, code) {
			return nil, d.ErrCodeTaken
		}
		out = append(out, code)
	}
	return out, nil
}

func (n NewCopies) add(ctx context.Context, tx Catalogue, book value.ID) (int, error) {
	codes, err := n.codes(ctx, tx)
	if err != nil || len(codes) == 0 {
		return 0, err
	}
	return len(codes), tx.AddCopies(ctx, book, codes)
}

// AddBook adds a title with its first copies.
func (s *Service) AddBook(ctx context.Context, key string, b d.Book, copies NewCopies) (BookDetail, bool, error) {
	me, err := s.librarian(ctx, writeBooks)
	if err != nil {
		return BookDetail{}, false, err
	}
	if b, err = b.Clean(); err != nil {
		return BookDetail{}, false, err
	}
	codes, err := copies.typedCodes()
	if err != nil {
		return BookDetail{}, false, err
	}
	request, err := submission(key, b, copies.Count, codes)
	if err != nil {
		return BookDetail{}, false, err
	}
	b.ID, b.Version = value.NewID(), 1
	replay := false
	err = s.Store.Catalogue(ctx, true, func(tx Catalogue) error {
		id, added, err := tx.AddBook(ctx, b, me.Staff, request)
		if err != nil {
			return err
		}
		if !added {
			replay, b.ID = true, id
			return nil
		}
		n, err := copies.add(ctx, tx, id)
		if err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "library.book.create", Target: "library.book", ID: id, Fields: map[string]any{"copies": n}})
	})
	if err != nil {
		return BookDetail{}, false, err
	}
	out, err := s.Book(ctx, b.ID)
	return out, replay, err
}

// change runs a write on one title at the version the caller read.
func (s *Service) change(ctx context.Context, id value.ID, version int32, write func(Catalogue, d.Book) (map[string]any, error)) (BookDetail, error) {
	if _, err := s.librarian(ctx, writeBooks); err != nil {
		return BookDetail{}, err
	}
	err := s.Store.Catalogue(ctx, true, func(tx Catalogue) error {
		old, err := tx.Book(ctx, id, true)
		if err != nil {
			return err
		}
		if old.Version != version {
			return &d.VersionError{Current: old.Version}
		}
		old.Version++
		fields, err := write(tx, old)
		if err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "library.book.update", Target: "library.book", ID: id, Fields: fields})
	})
	if err != nil {
		return BookDetail{}, err
	}
	return s.Book(ctx, id)
}

// SaveBook changes a title. Its copies stay.
func (s *Service) SaveBook(ctx context.Context, version int32, b d.Book) (BookDetail, error) {
	b, err := b.Clean()
	if err != nil {
		return BookDetail{}, err
	}
	return s.change(ctx, b.ID, version, func(tx Catalogue, old d.Book) (map[string]any, error) {
		b.Version = old.Version
		return map[string]any{"lendable": b.Lendable}, tx.SaveBook(ctx, b)
	})
}

// AddCopies adds copies to a title. The title moves to a new version, so a retry cannot add them twice.
func (s *Service) AddCopies(ctx context.Context, id value.ID, version int32, copies NewCopies) (BookDetail, error) {
	return s.change(ctx, id, version, func(tx Catalogue, b d.Book) (map[string]any, error) {
		n, err := copies.add(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		return map[string]any{"copies": n}, tx.SaveBook(ctx, b)
	})
}

// SaveCopy puts a copy in or out of service. A copy that is on loan can only be reported lost, which ends the loan.
func (s *Service) SaveCopy(ctx context.Context, id value.ID, version int32, state string) (BookDetail, error) {
	me, err := s.librarian(ctx, writeBooks)
	if err != nil {
		return BookDetail{}, err
	}
	var book value.ID
	err = s.Store.Catalogue(ctx, true, func(tx Catalogue) error {
		c, err := tx.Copy(ctx, id)
		if err != nil {
			return err
		}
		if c.Version != version {
			return &d.VersionError{Current: c.Version}
		}
		book = c.Book
		if err := endAsLost(ctx, tx, me, id, state); err != nil {
			return err
		}
		c.State, c.Version = state, c.Version+1
		if err := tx.SaveCopy(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "library.copy.update", Target: "library.copy", ID: id, Fields: map[string]any{"status": state}})
	})
	if err != nil {
		return BookDetail{}, err
	}
	return s.Book(ctx, book)
}

func endAsLost(ctx context.Context, tx Catalogue, me Person, copyID value.ID, state string) error {
	loan, err := tx.OpenLoan(ctx, copyID)
	if errors.Is(err, d.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if state != d.Lost {
		return d.ErrCopyOut
	}
	loan.EndedAt, loan.Outcome, loan.Version = me.At, d.EndedLost, loan.Version+1
	if err := tx.SaveLoan(ctx, loan); err != nil {
		return err
	}
	return tx.Record(ctx, Change{Action: "library.loan.end", Target: "library.loan", ID: loan.ID, Fields: map[string]any{"status": d.EndedLost}})
}
