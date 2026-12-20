//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type debitAccess struct {
	entitlement.Service
	off bool
}

func (d debitAccess) Check(_ context.Context, _ string, w bool) error {
	if d.off {
		return entitlement.ErrModuleNotActive
	}
	if w {
		return entitlement.ErrModuleReadOnly
	}
	return nil
}

func TestDebitTasksAndEntitlement(t *testing.T) {
	x := cashSetup(t)
	safe := credit(t, x)
	s := debitStore(x)
	p := purpose(t, x)
	for range 3 {
		request(t, x, s, p.ID, 500)
	}
	if _, _, err := s.Purpose(x.ctx, x.counter, domain.PurposeChange{Name: "Atlas", Action: "propose", Key: "map"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Payment(x.ctx, x.counter, domain.PaymentCommand{Action: "create", Key: "pay", Body: domain.CreatePurposePaymentRequest{PurposeID: p.ID, Amount: 1000, PaidFromAccountID: safe, Recipient: "Toko Buku", Reference: "INV-2"}}); err != nil {
		t.Fatal(err)
	}
	rows, err := s.DebitTasks(x.ctx, domain.CashActor{Staff: value.NewID(), Principal: true}, 10, "")
	if err != nil || len(rows) != 2 || rows[0].Kind != "purpose_change_awaiting_approval" || rows[1].Kind != "purpose_payment_awaiting_approval" {
		t.Fatal(rows, err)
	}
	rows, err = s.DebitTasks(x.ctx, x.counter, 10, "")
	if err != nil || len(rows) != 3 || rows[0].Kind != "deduction_awaiting_guardian" {
		t.Fatal(rows, err)
	}
	s.Entitlement = debitAccess{}
	q := domain.DebitFilter{Kind: "deduction", Limit: 20}
	if list, err := s.Requests(x.ctx, q); err != nil || len(list) != 3 {
		t.Fatal(err)
	}
	if _, _, err := s.Deductions(x.ctx, x.counter, "blocked", domain.CreateDeductionsRequest{}); !errors.Is(err, entitlement.ErrModuleReadOnly) {
		t.Fatal(err)
	}
	s.Entitlement = debitAccess{off: true}
	if _, err := s.Requests(x.ctx, q); !errors.Is(err, entitlement.ErrModuleNotActive) {
		t.Fatal(err)
	}
}
