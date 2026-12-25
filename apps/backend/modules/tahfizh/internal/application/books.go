package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

func (s *Service) books(ctx context.Context) (books []d.Book, err error) {
	err = s.Store.Within(ctx, func(tx Session) (err error) {
		books, err = tx.Books(ctx)
		return err
	})
	return books, err
}

// SetBooks makes this the list of books pupils learn to read from; one without an ID is new (FR-012).
func (s *Service) SetBooks(ctx context.Context, books []d.Book) error {
	me, err := s.School.Caller(ctx, ManageHalaqah)
	if err != nil {
		return err
	}
	if !me.All {
		return d.ErrNotFound
	}
	if books, err = d.CleanBooks(books); err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		have, err := tx.Books(ctx)
		if err != nil {
			return err
		}
		for i := range books {
			switch id := books[i].ID; {
			case id == (value.ID{}):
				books[i].ID = value.NewID()
			case !slices.ContainsFunc(have, func(b d.Book) bool { return b.ID == id && !b.Archived }):
				return d.ErrNotFound
			}
		}
		if err := tx.SaveBooks(ctx, books); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "tahfizh.books.update", Target: "tahfizh.book", ID: me.Account, Fields: map[string]any{"books": len(books)}})
	})
}
