package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// Deposit records a collective deposit. Retrying with the same key is safe.
func (s *Savings) Deposit(ctx context.Context, d domain.CollectiveDeposit) (domain.Receipt, error) {
	if err := d.Validate(); err != nil {
		return domain.Receipt{}, err
	}
	if s.Clearance != nil {
		if err := s.Clearance(ctx); err != nil {
			return domain.Receipt{}, err
		}
	}
	batch, replayed, err := s.repo.RecordDeposit(ctx, d)
	if err != nil {
		return domain.Receipt{}, fmt.Errorf("record deposit: %w", err)
	}
	return domain.Receipt{Replayed: replayed, BatchID: batch, Total: d.Total(), Count: len(d.Lines)}, nil
}
