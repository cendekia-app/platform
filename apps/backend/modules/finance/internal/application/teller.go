package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// CardReader looks up an exact code under the caller's unit and account-read scope.
type CardReader interface {
	Scan(context.Context, string) (domain.Candidate, domain.Card, error)
}

// TellerClass uses the single current placement of the account selected at the desk.
func (a Access) TellerClass() (value.ID, error) {
	if (a.Role != "teller" && a.Role != "treasurer") || a.Staff == (value.ID{}) {
		return value.ID{}, domain.ErrForbidden
	}
	if len(a.Classes) != 1 || a.Classes[0] == (value.ID{}) {
		return value.ID{}, domain.ErrNotRegistered
	}
	return a.Classes[0], nil
}
