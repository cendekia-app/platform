package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type cashRoles struct {
	staff value.ID
	role  string
}

func (f cashRoles) CurrentStaff(context.Context) (value.ID, error) { return f.staff, nil }
func (f cashRoles) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if role == f.role {
		return []value.ID{f.staff}, nil
	}
	return nil, nil
}

type fakeCash struct {
	application.HandoverStore
	called bool
}

func (f *fakeCash) ChangeHandover(_ context.Context, a domain.CashActor, _ domain.HandoverCommand) (domain.Handover, bool, error) {
	f.called = a.Treasurer || a.Principal
	return domain.Handover{}, false, nil
}
func TestHandoverCaller(t *testing.T) {
	for _, tc := range []struct {
		role  string
		write bool
		want  error
	}{
		{"treasurer", true, nil}, {"principal", true, nil}, {"treasurer", false, domain.ErrForbidden}, {"homeroom_teacher", true, domain.ErrForbidden}, {"foundation_board", true, domain.ErrForbidden},
	} {
		f := &fakeCash{}
		s := application.Handovers{Roles: cashRoles{value.NewID(), tc.role}, Store: f}
		ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Write: tc.write})
		_, _, _, err := s.Change(ctx, domain.HandoverCommand{Action: "count"})
		if !errors.Is(err, tc.want) || f.called != (tc.want == nil) {
			t.Errorf("%s write=%v: %v called=%v", tc.role, tc.write, err, f.called)
		}
	}
}
func TestCustodyConservation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		draw := func(name string) value.Rupiah { return value.Rupiah(rapid.Int64Range(0, 100_000_000).Draw(t, name)) }
		old, other, late := draw("old"), draw("other"), draw("late")
		h := domain.Handover{Expected: old + other, State: "open"}
		target := (old + 1 + draw("delta")) % 100_000_001
		actor := domain.CashActor{Staff: value.NewID()}
		if err := h.Apply(actor, domain.HandoverCommand{Action: "count", Amount: target + other}, 0, time.Time{}); err != nil {
			t.Fatal(err)
		}
		if target != old {
			if h.State != "disputed" {
				t.Fatalf("expected dispute for %d -> %d", old, target)
			}
			if err := h.Apply(actor, domain.HandoverCommand{Action: "correct", Amount: target}, old, time.Time{}); err != nil {
				t.Fatal(err)
			}
		}
		remaining := old + other + late + (target - old) - h.Expected
		if h.State != "closed" || remaining != late || h.Expected != target+other || h.Expected < 0 {
			t.Fatalf("handover %+v, remaining %d", h, remaining)
		}
	})
}
