package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
)

// Row is one line of a table the school brings in.
type Row struct {
	Book   d.Book
	Copies NewCopies
}

// Why a row, or one of its copies, was left out.
const (
	NoTitle   = "no-title"
	BadCode   = "bad-code"
	CodeTaken = "code-taken"
	Known     = "known" // the title is there and the row brings no new copy
)

// Skipped names a line by its place in the table, and the code when only that copy was left out.
type Skipped struct {
	Row          int32
	Reason, Code string
}

// Imported counts what a table added.
type Imported struct {
	Books, Copies int32
	Skipped       []Skipped
}

// Import adds every valid title with its copies in one transaction. A title that is there already only gets the copies whose
// codes are new, so the same table can come in twice.
func (s *Service) Import(ctx context.Context, rows []Row) (Imported, error) {
	me, err := s.librarian(ctx, writeBooks)
	if err != nil {
		return Imported{}, err
	}
	var out Imported
	err = s.Store.Catalogue(ctx, true, func(tx Catalogue) error {
		out = Imported{}
		taken, err := takenCodes(ctx, tx, rows)
		if err != nil {
			return err
		}
		for i, row := range rows {
			if err := out.bring(ctx, tx, me, int32(i), row, taken); err != nil { //nolint:gosec // the contract limits the rows
				return err
			}
		}
		return tx.Record(ctx, Change{Action: "library.book.import", Target: "library.book", ID: value.NewID(), Fields: map[string]any{"books": out.Books, "copies": out.Copies, "skipped": len(out.Skipped)}})
	})
	return out, err
}

func takenCodes(ctx context.Context, tx Catalogue, rows []Row) (map[string]bool, error) {
	var codes []string
	for _, row := range rows {
		for _, raw := range row.Copies.Codes {
			if code, ok := d.Code(raw); ok {
				codes = append(codes, code)
			}
		}
	}
	return tx.TakenCodes(ctx, codes)
}

func (out *Imported) bring(ctx context.Context, tx Catalogue, me Person, line int32, row Row, taken map[string]bool) error {
	book, err := row.Book.Clean()
	if err != nil {
		out.Skipped = append(out.Skipped, Skipped{Row: line, Reason: NoTitle})
		return nil //nolint:nilerr // the row is reported
	}
	copies := NewCopies{Count: row.Copies.Count}
	for _, raw := range row.Copies.Codes {
		code, ok := d.Code(raw)
		switch {
		case !ok:
			out.Skipped = append(out.Skipped, Skipped{Row: line, Reason: BadCode, Code: raw})
		case taken[code]:
			out.Skipped = append(out.Skipped, Skipped{Row: line, Reason: CodeTaken, Code: code})
		default:
			taken[code] = true
			copies.Codes = append(copies.Codes, code)
		}
	}
	if len(row.Copies.Codes) > 0 {
		copies.Count = 0 // a refused code is no reason to invent another
	}
	known, err := tx.Alike(ctx, book)
	switch {
	case errors.Is(err, d.ErrNotFound):
		book.ID, book.Version = value.NewID(), 1
		if _, _, err := tx.AddBook(ctx, book, me.Staff, Submission{Key: "import:" + book.ID.String()}); err != nil {
			return err
		}
		out.Books++
	case err != nil:
		return err
	case len(copies.Codes) == 0:
		if len(row.Copies.Codes) == 0 {
			out.Skipped = append(out.Skipped, Skipped{Row: line, Reason: Known})
		}
		return nil
	default:
		book = known
	}
	n, err := copies.add(ctx, tx, book.ID)
	out.Copies += int32(n) //nolint:gosec // at most a few copies in a row
	return err
}
