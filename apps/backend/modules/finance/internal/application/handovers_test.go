package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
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
func (f cashRoles) CurrentRoles(context.Context) ([]string, error) { return []string{f.role}, nil }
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

func TestSavingsTasksRefuseTeachers(t *testing.T) {
	ctx := tenancy.With(context.Background(), tenancy.Scope{Unit: value.NewID()})
	s := application.SavingsTasks{Roles: cashRoles{value.NewID(), "homeroom_teacher"}}
	if _, err := s.List(ctx, application.TaskFilter{}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal(err)
	}
}

type missingStaff struct{ cashRoles }

func (missingStaff) CurrentStaff(context.Context) (value.ID, error) {
	return value.ID{}, authz.ErrForbidden
}
func TestCashMissingStaff(t *testing.T) {
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Write: true})
	for _, write := range []bool{false, true} {
		if _, err := application.CashCaller(ctx, missingStaff{}, write); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("missing staff: %v", err)
		}
	}
}
