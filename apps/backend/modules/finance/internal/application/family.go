package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// FamilySavingsStore reads the savings account of the child of a family request.
type FamilySavingsStore interface {
	// ChildSavings returns domain.ErrAccountNotFound for a child without an account.
	ChildSavings(ctx context.Context, p ledger.Page) (domain.Account, ledger.MovementPage, error)
}

// FamilySavings shows a guardian the balance of their child and what changed it (0036 FR-011). Money the school has not
// counted yet is no balance, so it does not appear.
type FamilySavings struct {
	Store FamilySavingsStore
	Audit audit.Service
}

// Read returns the account with one page of movements, newest first.
func (f FamilySavings) Read(ctx context.Context, p ledger.Page) (domain.Account, ledger.MovementPage, error) {
	if f.Store == nil || f.Audit == nil {
		return domain.Account{}, ledger.MovementPage{}, domain.ErrUnavailable
	}
	a, page, err := f.Store.ChildSavings(ctx, p)
	if err != nil {
		return a, page, err
	}
	if err := audit.RecordChildRead(ctx, f.Audit, "getChildSavings"); err != nil {
		return domain.Account{}, ledger.MovementPage{}, fmt.Errorf("record savings read: %w", err)
	}
	return a, page, nil
}
