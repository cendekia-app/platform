// Package application coordinates prepaid credit reservations and settlements.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// Entries appends a movement and returns the stored result, including on replay.
type Entries interface {
	Reserve(context.Context, domain.Feature, string, string, int32, time.Time) (domain.Reservation, error)
	Settle(context.Context, value.ID, domain.SettlementKind, int32, string, time.Time) (domain.Settlement, error)
}

type Credits struct {
	entries Entries
	clock   value.Clock
}

func NewCredits(entries Entries, clock value.Clock) *Credits {
	return &Credits{entries: entries, clock: clock}
}

func (c *Credits) Reserve(ctx context.Context, feature domain.Feature, source, ref string, quantity int32) (domain.Reservation, error) {
	if quantity < 1 || quantity > 1_000_000 {
		return domain.Reservation{}, domain.ErrInvalidQuantity
	}
	return c.entries.Reserve(ctx, feature, source, ref, quantity, c.clock.Now())
}

func (c *Credits) Consume(ctx context.Context, id value.ID, quantity int32, evidence string) (domain.Settlement, error) {
	if quantity < 0 {
		return domain.Settlement{}, domain.ErrInvalidQuantity
	}
	return c.settle(ctx, id, domain.SettlementConsume, quantity, evidence)
}

func (c *Credits) Release(ctx context.Context, id value.ID, evidence string) (domain.Settlement, error) {
	return c.settle(ctx, id, domain.SettlementRelease, 0, evidence)
}

func (c *Credits) settle(ctx context.Context, id value.ID, kind domain.SettlementKind, quantity int32, evidence string) (domain.Settlement, error) {
	s, err := c.entries.Settle(ctx, id, kind, quantity, evidence, c.clock.Now())
	if err != nil {
		return domain.Settlement{}, err
	}
	if err := s.Match(kind, quantity, evidence); err != nil {
		return domain.Settlement{}, err
	}
	return s, nil
}
