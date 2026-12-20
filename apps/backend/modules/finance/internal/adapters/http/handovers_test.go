package http

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestHandoverBlindResponse(t *testing.T) {
	h := domain.Handover{Holder: value.NewID(), State: "open", Expected: 485000}
	for _, a := range []domain.CashActor{{Staff: h.Holder}, {Treasurer: true}, {Principal: true}} {
		raw, err := json.Marshal(handoverBody(h, a))
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err = json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"expectedAmount", "differenceAmount"} {
			if _, exists := fields[key]; exists {
				t.Fatal("disclosed", key)
			}
		}
	}
	h.State = "disputed"
	h.Counts = []domain.CashCount{{Amount: 475000}}
	body := handoverBody(h, domain.CashActor{Treasurer: true})
	if body.ExpectedAmount == nil || *body.ExpectedAmount != 485000 || body.DifferenceAmount == nil || *body.DifferenceAmount != -10000 {
		t.Fatal(body)
	}
}

func TestSettlementProblems(t *testing.T) {
	for _, err := range []error{domain.ErrNotShortage, domain.ErrOverpayment} {
		var p *app.ProblemDetails
		if !errors.As(cashProblem(err), &p) || p.Status != 422 || p.Type != "https://cendekia.app/problems/"+err.Error() {
			t.Fatalf("problem %+v", p)
		}
	}
}

func TestCorrectionLineVisibility(t *testing.T) {
	h := domain.Handover{Holder: value.NewID(), HolderName: "Petugas contoh", State: "disputed", CorrectionLines: []domain.CorrectionLine{{ID: value.NewID(), Receipt: "R-001", Amount: 5000}}}
	holder := domain.CashActor{Staff: h.Holder, Collector: true}
	body := handoverBody(h, holder)
	if len(body.CorrectionLines) != 1 || body.CorrectionLines[0].DepositLineID != h.CorrectionLines[0].ID || body.HolderName != h.HolderName {
		t.Fatal("missing correction choice or holder name")
	}
	for _, a := range []domain.CashActor{{Staff: value.NewID(), Collector: true}, {Treasurer: true}, {Board: true}} {
		if len(handoverBody(h, a).CorrectionLines) != 0 {
			t.Fatal("another reader received deposit details")
		}
	}
	h.State = "open"
	if len(handoverBody(h, holder).CorrectionLines) != 0 {
		t.Fatal("open count leaked deposit details")
	}
}
