package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// ErrInvalidAccount means a savings account is missing an account or student ID.
var ErrInvalidAccount = errors.New("rekening atau murid wajib memiliki id")

// EnsureAccounts creates any missing savings accounts for the current unit.
func (s *Savings) EnsureAccounts(ctx context.Context, accounts []domain.Account) (int, error) {
	if len(accounts) == 0 {
		return 0, nil
	}
	for _, a := range accounts {
		if a.ID == uuid.Nil || a.StudentID == uuid.Nil {
			return 0, ErrInvalidAccount
		}
	}
	if s.Clearance != nil {
		if err := s.Clearance(ctx); err != nil {
			return 0, err
		}
	}
	created, err := s.repo.EnsureAccounts(ctx, accounts)
	if err != nil {
		return 0, fmt.Errorf("ensure savings accounts: %w", err)
	}
	return created, nil
}
