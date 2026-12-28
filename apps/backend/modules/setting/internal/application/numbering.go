// Package application holds setting's use cases and the ports they need.
package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// NumberStore is the port numbering needs from storage. Every method acts on the unit of ctx.
type NumberStore interface {
	// ListSeries returns the unit's series by code after the given code, registered ones included before their first use.
	ListSeries(ctx context.Context, after string, limit int, today value.Date) ([]domain.Series, error)
	// UpdateSeries applies change to a series at the version the caller read, in one transaction. It returns
	// ErrSeriesNotFound, ErrStaleVersion, ErrSeriesInUse or an error wrapping ErrInvalidFormat.
	UpdateSeries(ctx context.Context, id value.ID, version int32, change domain.SeriesChange, today value.Date) (domain.Series, error)
	// ListIssued returns the numbers issued in a period by sequence after afterSeq.
	ListIssued(ctx context.Context, id value.ID, period string, afterSeq int64, limit int) ([]domain.Issued, error)
}

// Numbering lists and changes number series and lists the numbers they issued.
type Numbering struct {
	Store NumberStore
	Clock value.Clock
}

// List returns up to limit series ordered by code after the given code.
func (n *Numbering) List(ctx context.Context, after string, limit int) ([]domain.Series, error) {
	rows, err := n.Store.ListSeries(ctx, after, limit, value.Today(n.Clock))
	if err != nil {
		return nil, fmt.Errorf("list number series: %w", err)
	}
	return rows, nil
}

// Update changes a series. The format is checked against the reset period the series will have.
func (n *Numbering) Update(ctx context.Context, id value.ID, version int32, change domain.SeriesChange) (domain.Series, error) {
	if change.Reset != nil && !change.Reset.Valid() {
		return domain.Series{}, domain.Invalid("periode reset tidak dikenal")
	}
	if change.Format != nil {
		// What no period allows is refused before the series is read.
		if err := domain.ValidateFormat(*change.Format, domain.Never); err != nil {
			return domain.Series{}, fmt.Errorf("update number series: %w", err)
		}
	}
	s, err := n.Store.UpdateSeries(ctx, id, version, change, value.Today(n.Clock))
	if err != nil {
		return domain.Series{}, fmt.Errorf("update number series: %w", err)
	}
	return s, nil
}

// Issued returns up to limit numbers issued in a period, in sequence order after afterSeq.
func (n *Numbering) Issued(ctx context.Context, id value.ID, period string, afterSeq int64, limit int) ([]domain.Issued, error) {
	rows, err := n.Store.ListIssued(ctx, id, period, afterSeq, limit)
	if err != nil {
		return nil, fmt.Errorf("list issued numbers: %w", err)
	}
	return rows, nil
}
