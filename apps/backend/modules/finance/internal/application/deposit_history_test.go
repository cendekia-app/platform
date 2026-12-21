package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type depositPage []domain.RecordedDeposit

func (p depositPage) DepositPage(_ context.Context, f application.DepositFilter) ([]domain.RecordedDeposit, error) {
	if f.ID != nil {
		return p[:1], nil
	}
	return p, nil
}

func TestDepositHistoryAudit(t *testing.T) {
	first := value.NewID()
	h := application.DepositHistory{
		Store:  depositPage{{ID: first}, {ID: value.NewID()}},
		Access: &readPolicy{filter: access.Filter{All: true}}, Clock: value.SystemClock{},
	}
	for op, id := range map[string]*value.ID{"listDeposits": nil, "getDeposit": &first} {
		t.Run(op, func(t *testing.T) {
			h := h
			f := application.DepositFilter{Limit: 1, ID: id}
			rows, next, err := h.List(t.Context(), f, "")
			if !errors.Is(err, domain.ErrAuditUnavailable) || len(rows) != 0 || next != "" {
				t.Fatalf("missing audit service: got %d rows, cursor %q, error %v", len(rows), next, err)
			}
			log := &recorder{fail: true}
			h.Audit = log
			rows, next, err = h.List(t.Context(), f, "")
			if !errors.Is(err, domain.ErrAuditUnavailable) || len(rows) != 0 || next != "" {
				t.Fatalf("audit failed: got %d rows, cursor %q, error %v", len(rows), next, err)
			}
			log.fail = false
			rows, next, err = h.List(t.Context(), f, "")
			if err != nil || len(rows) != 1 || rows[0].ID != first || (next != "") != (id == nil) || len(log.reads) != 1 {
				t.Fatalf("rows %d, cursor %q, reads %d, error %v", len(rows), next, len(log.reads), err)
			}
			got := log.reads[0]
			if got.Operation != op || got.Purpose != "view" || got.TargetType != "finance.deposit" || got.TargetCount != 1 || len(got.TargetIDs) != 1 || got.TargetIDs[0] != first {
				t.Fatalf("unexpected read: %+v", got)
			}
		})
	}
}
