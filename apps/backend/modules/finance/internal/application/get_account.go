package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// Account returns one account with its current balance.
func (s *Savings) Account(ctx context.Context, id value.ID) (domain.Account, error) {
	acc, err := s.repo.Account(ctx, id)
	if err != nil {
		return domain.Account{}, fmt.Errorf("savings account: %w", err)
	}
	return acc, nil
}
