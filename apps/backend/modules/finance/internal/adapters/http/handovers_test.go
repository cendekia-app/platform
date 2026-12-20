package http

import (
	"encoding/json"
	"testing"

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
