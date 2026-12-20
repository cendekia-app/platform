package finance

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
)

type guardLookup struct {
	Service
	unit   value.ID
	starts value.Date
}

func (g guardLookup) RegionalClearance(_ context.Context, unit value.ID, on value.Date) (value.ID, error) {
	if unit != g.unit || on != g.starts {
		return value.ID{}, ErrSavingsNotCleared
	}
	return value.NewID(), nil
}

func TestRegionalActivationGuard(t *testing.T) {
	unit := value.NewID()
	on := value.Today(value.SystemClock{}).AddDays(4)
	g := newActivationGuard(guardLookup{unit: unit, starts: on})
	if g.Module() != Name || g.Allow(t.Context(), unit, on) != nil {
		t.Fatal("covered activation refused")
	}
	var refusal *entitlement.GuardRefusal
	if !errors.As(g.Allow(t.Context(), unit, on.AddDays(1)), &refusal) || refusal.Code != "savings-not-cleared" {
		t.Fatal("uncovered activation allowed")
	}
}
