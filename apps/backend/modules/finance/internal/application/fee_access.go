package application

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// FeesFlag switches school fees on for a unit.
const FeesFlag = "finance.fees"

type FeeAccess struct {
	GuardianVerification bool
	Gateway              PaymentGateway
	Store                FeeStore
	Access               access.Service
	Entitlement          entitlement.Service
	Flags                *flag.Store
}

type FeeError string

func (e FeeError) Error() string { return string(e) }

const (
	FeeUnauthorised       FeeError = "fee-not-authorised"
	FeeCustodyUnavailable FeeError = "custody-unavailable"
	FeeDependency         FeeError = "dependency-unavailable"
	FeeForbidden          FeeError = "forbidden"
	FeeReadOnly           FeeError = "flow-read-only"
)

func (a FeeAccess) Authorize(ctx context.Context, permission string, write bool) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || len(scope.Units) != 0 || !scope.Write && write {
		return FeeForbidden
	}
	if err := a.checkRollout(ctx, permission, scope.Unit, write); err != nil {
		return err
	}
	if a.Entitlement == nil || a.Access == nil {
		return FeeDependency
	}
	if err := a.Entitlement.Check(ctx, "finance", write); err != nil {
		if errors.Is(err, entitlement.ErrModuleNotActive) {
			return FeeError("module-not-active")
		}
		if errors.Is(err, entitlement.ErrModuleReadOnly) {
			return FeeError("module-read-only")
		}
		return FeeDependency
	}
	if err := a.Access.Can(ctx, permission, access.Target{}); err != nil {
		return FeeForbidden
	}
	return nil
}
func (a FeeAccess) checkRollout(ctx context.Context, permission string, unit value.ID, write bool) error {
	if err := a.gatewayRollout(ctx, permission, unit); err != nil {
		return err
	}
	if strings.HasPrefix(permission, "finance.guardian_fee_") {
		if write || !a.GuardianVerification || a.Flags == nil {
			return FeeForbidden
		}
		enabled, e := a.Flags.Enabled(ctx, "finance.guardian_fee_web", unit, false)
		if e != nil || !enabled {
			return FeeForbidden
		}
	}
	if write {
		if a.Flags == nil {
			return FeeReadOnly
		}
		enabled, err := a.Flags.Enabled(ctx, FeesFlag, unit, false)
		if err != nil {
			return FeeDependency
		}
		if !enabled {
			return FeeReadOnly
		}
	}
	return nil
}

// CheckFeeRule is called again in the posting transaction. A flag cannot substitute for the signed rule.
func CheckFeeRule(rule org.FeeAuthority, on value.Date, kind string, custody, opening bool) error {
	if e := validAuthority(rule, on); e != nil {
		return e
	}
	if kind == "contribution" {
		if !rule.AcceptVoluntary || opening {
			return FeeUnauthorised
		}
	} else if rule.Ownership != "private" || !rule.ReliefApproved || !slices.Contains(rule.AllowedFeeKinds, kind) || !slices.Contains([]string{"spp", "activity", "admission", "reenrolment"}, kind) {
		return FeeUnauthorised
	}
	if custody && !rule.CustodyApproved || opening && (!rule.OpeningApproved || !rule.CustodyApproved) {
		return FeeCustodyUnavailable
	}
	return nil
}
func validAuthority(rule org.FeeAuthority, on value.Date) error {
	if rule.AuthorityRecordID == (value.ID{}) || rule.Revision < 1 || on.IsZero() || rule.ValidFrom.IsZero() || on.Before(rule.ValidFrom) || on.After(rule.ValidThrough) ||
		(rule.EducationStream != "sekolah" && rule.EducationStream != "madrasah") || (rule.Ownership != "private" && rule.Ownership != "public") {
		return FeeUnauthorised
	}
	return nil
}

func (a FeeAccess) gatewayRollout(ctx context.Context, permission string, unit value.ID) error {
	switchKey := ""
	switch {
	case strings.HasPrefix(permission, "finance.gateway_bank_import."):
		switchKey = "finance.bank_statements"
	case strings.HasPrefix(permission, "finance.gateway_payment."), strings.HasPrefix(permission, "finance.collection_refund."), strings.HasPrefix(permission, "finance.gateway_settlement."), strings.HasPrefix(permission, "finance.gateway_reconciliation."):
		switchKey = OnlineFlag
	}
	if switchKey != "" {
		if a.Flags == nil {
			return FeeForbidden
		}
		enabled, err := a.Flags.Enabled(ctx, switchKey, unit, false)
		if err != nil {
			return FeeDependency
		}
		if !enabled {
			return FeeForbidden
		}
	}
	return nil
}
