package application

import (
	"context"
	"encoding/base64"
	"fmt"
	"math"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// DepositFilter intersects the caller's current relation with the requested page.
type DepositFilter struct {
	Scope               access.Filter
	ID, Class, Staff    *value.ID
	Channel             string
	From, To, BeforeDay value.Date
	BeforeID            value.ID
	Counter             value.ID
	Limit               int32
}

type DepositHistory struct {
	Access access.Service
	Roles  AccountRoles
	Audit  audit.Service
	Clock  value.Clock
	Store  interface {
		DepositPage(context.Context, DepositFilter) ([]domain.RecordedDeposit, error)
	}
}

func (h DepositHistory) List(ctx context.Context, f DepositFilter, cursor string) ([]domain.RecordedDeposit, string, error) {
	if h.Store == nil || h.Access == nil {
		return nil, "", domain.ErrUnavailable
	}
	if h.Audit == nil {
		return nil, "", domain.ErrAuditUnavailable
	}
	if f.Limit < 1 || f.Limit > 200 {
		return nil, "", ledger.ErrInvalidCursor
	}
	if err := f.applyCursor(cursor); err != nil {
		return nil, "", err
	}
	scope, err := h.Access.Filter(ctx, "finance.deposit.read", value.Today(h.Clock))
	if err != nil {
		return nil, "", fmt.Errorf("deposit access: %w", err)
	}
	if scope.IsEmpty() {
		return nil, "", nil
	}
	f.Scope = scope
	if f.Counter, err = CounterStaff(ctx, h.Access, h.Roles); err != nil {
		return nil, "", fmt.Errorf("deposit counter: %w", err)
	}
	f.Limit++
	rows, err := h.Store.DepositPage(ctx, f)
	if err != nil {
		return nil, "", fmt.Errorf("deposit history: %w", err)
	}
	var next string
	if len(rows) == int(f.Limit) {
		rows = rows[:len(rows)-1]
		last := rows[len(rows)-1]
		next = base64.RawURLEncoding.EncodeToString(append([]byte(last.On.String()), last.ID[:]...))
	}
	if err := h.recordRead(ctx, f, rows); err != nil {
		return nil, "", err
	}
	return rows, next, nil
}

func (h DepositHistory) recordRead(ctx context.Context, f DepositFilter, rows []domain.RecordedDeposit) error {
	if len(rows) == 0 {
		return nil
	}
	op := "listDeposits"
	if f.ID != nil {
		op = "getDeposit"
	}
	ids := make([]value.ID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	if err := h.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "finance.deposit", TargetIDs: ids, TargetCount: int32(min(len(ids), math.MaxInt32))}); err != nil {
		return fmt.Errorf("record deposit read: %w: %w", domain.ErrAuditUnavailable, err)
	}
	return nil
}

func (f *DepositFilter) applyCursor(cursor string) error {
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || len(raw) != 26 {
			return ledger.ErrInvalidCursor
		}
		f.BeforeDay, err = value.ParseDate(string(raw[:10]))
		copy(f.BeforeID[:], raw[10:])
		if err != nil || f.BeforeID == (value.ID{}) {
			return ledger.ErrInvalidCursor
		}
	}
	return nil
}
