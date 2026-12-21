package application

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// DepositFilter intersects the caller's current relation with the requested page.
type DepositFilter struct {
	Scope               access.Filter
	ID, Class, Staff    *value.ID
	Channel             string
	From, To, BeforeDay value.Date
	BeforeID            value.ID
	Limit               int32
}

type DepositHistory struct {
	Access access.Service
	Clock  value.Clock
	Store  interface {
		DepositPage(context.Context, DepositFilter) ([]domain.RecordedDeposit, error)
	}
}

func (h DepositHistory) List(ctx context.Context, f DepositFilter, cursor string) ([]domain.RecordedDeposit, string, error) {
	if h.Store == nil || h.Access == nil {
		return nil, "", domain.ErrUnavailable
	}
	if f.Limit < 1 || f.Limit > 200 {
		return nil, "", ledger.ErrInvalidCursor
	}
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || len(raw) != 26 {
			return nil, "", ledger.ErrInvalidCursor
		}
		f.BeforeDay, err = value.ParseDate(string(raw[:10]))
		copy(f.BeforeID[:], raw[10:])
		if err != nil || f.BeforeID == (value.ID{}) {
			return nil, "", ledger.ErrInvalidCursor
		}
	}
	scope, err := h.Access.Filter(ctx, "finance.deposit.read", value.Today(h.Clock))
	if err != nil {
		return nil, "", fmt.Errorf("deposit access: %w", err)
	}
	if scope.IsEmpty() {
		return nil, "", nil
	}
	f.Scope = scope
	f.Limit++
	rows, err := h.Store.DepositPage(ctx, f)
	if err != nil {
		return nil, "", fmt.Errorf("deposit history: %w", err)
	}
	if len(rows) < int(f.Limit) {
		return rows, "", nil
	}
	rows = rows[:len(rows)-1]
	last := rows[len(rows)-1]
	return rows, base64.RawURLEncoding.EncodeToString(append([]byte(last.On.String()), last.ID[:]...)), nil
}
