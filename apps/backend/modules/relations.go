package modules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/adapters/fingerspot"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// BindRelations runs after service construction. Each of the source modules
// already depends on access, so the module graph cannot point back at them.
var BindRelations = fx.Options(fx.Provide(func() attendance.CardReader { return fingerspot.Reader{} }), fx.Invoke(bindRelations, bindFamilies))

type relationInputs struct {
	fx.In
	Binder   access.RelationBinder
	Plans    entitlement.PlanBinder `optional:"true"`
	Billing  billing.Plans          `optional:"true"`
	Accounts auth.Service
	People   people.Service `optional:"true"`
	Roster   roster.Service
	Clock    value.Clock
	Bus      event.Bus `optional:"true"`
}

type billingPlanLookup struct{ plans billing.Plans }

func (l billingPlanLookup) PlanExists(ctx context.Context, code string) (bool, error) {
	_, err := l.plans.Plan(ctx, code)
	if errors.Is(err, billing.ErrPlanNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func bindRelations(in relationInputs) error {
	in.Binder.Bind(in)
	if in.Plans != nil && in.Billing != nil {
		in.Plans.BindPlans(billingPlanLookup{plans: in.Billing})
	}
	// Contract-only applications have no relay or event bus.
	if in.Bus == nil {
		return nil
	}
	// Only worker processes relay events. API instances must rely on the read TTL.
	if err := in.Bus.Subscribe(roster.HomeroomAssigned, "access.invalidate_homeroom", in.homeroom); err != nil {
		return fmt.Errorf("bind relations: %w", err)
	}
	if err := in.Bus.Subscribe(roster.EnrolmentChanged, "access.invalidate_enrolment", in.enrolment); err != nil {
		return fmt.Errorf("bind relations: %w", err)
	}
	return nil
}

func (in relationInputs) StaffOf(ctx context.Context, subject string) (value.ID, bool, error) {
	id, err := value.ParseID(subject)
	scope, ok := tenancy.From(ctx)
	if err != nil || !ok || scope.Unit == (value.ID{}) || in.People == nil {
		return value.ID{}, false, access.ErrForbidden
	}
	a, err := in.Accounts.Account(ctx, id)
	if err != nil {
		return value.ID{}, false, err
	}
	return in.eligible(ctx, scope, a)
}

func (in relationInputs) StaffForAccounts(ctx context.Context, ids []value.ID) (map[value.ID]value.ID, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || in.People == nil {
		return nil, access.ErrForbidden
	}
	result := make(map[value.ID]value.ID, len(ids))
	for batch := range slices.Chunk(ids, 200) {
		rows, err := in.Accounts.Accounts(ctx, batch)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			id, found, err := in.eligible(ctx, scope, row)
			if err != nil {
				return nil, err
			}
			if found {
				result[row.ID] = id
			}
		}
	}
	return result, nil
}

// StaffNames is empty when people is not in the application, as when the API is only described.
func (in relationInputs) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if in.People == nil {
		return nil, nil
	}
	return in.People.StaffNames(ctx, staff)
}

func (in relationInputs) eligible(ctx context.Context, scope tenancy.Scope, a auth.AccountInfo) (value.ID, bool, error) {
	if a.Kind != auth.KindStaff || a.Status != auth.StatusActive || a.StaffID == nil || a.FoundationID == nil || *a.FoundationID != scope.Foundation {
		return value.ID{}, false, nil
	}
	// Somebody whose work here ended is no longer staff. That says nothing about the others in a list.
	err := in.People.StaffAssignable(ctx, *a.StaffID, value.Today(in.Clock))
	if errors.Is(err, people.ErrNotFound) {
		return value.ID{}, false, nil
	}
	if err != nil {
		return value.ID{}, false, err
	}
	return *a.StaffID, true, nil
}

func (in relationInputs) ClassGroupsLedBy(ctx context.Context, id value.ID, on value.Date) ([]value.ID, error) {
	return in.Roster.ClassGroupsLedBy(ctx, id, on)
}
func (in relationInputs) ClassGroupOf(ctx context.Context, id value.ID, on value.Date) (value.ID, bool, error) {
	group, err := in.Roster.ClassGroupOf(ctx, id, on)
	if errors.Is(err, roster.ErrNotFound) {
		return value.ID{}, false, nil
	}
	return group, err == nil, err
}

func (in relationInputs) homeroom(ctx context.Context, e event.Event) error {
	var p roster.HomeroomAssignedV1
	if json.Unmarshal(e.Payload, &p) != nil || p.UnitID != e.UnitID {
		return errors.New("access: invalid homeroom event")
	}
	var staff []value.ID
	for _, id := range []*value.ID{p.PreviousStaffID, p.StaffID} {
		if id != nil {
			staff = append(staff, *id)
		}
	}
	return in.Binder.Invalidate(ctx, e, staff, nil)
}
func (in relationInputs) enrolment(ctx context.Context, e event.Event) error {
	var p roster.EnrolmentChangedV1
	if json.Unmarshal(e.Payload, &p) != nil || p.UnitID != e.UnitID || p.StudentID == (value.ID{}) {
		return errors.New("access: invalid enrolment event")
	}
	return in.Binder.Invalidate(ctx, e, nil, &p.StudentID)
}
