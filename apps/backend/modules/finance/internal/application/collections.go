package application

import (
	"context"
	"encoding/base64"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
)

type CollectionStore interface {
	Bills(context.Context, string) (ChildBills, error)
	Request(context.Context, CollectionRequest, string) (value.ID, error)
	Provision(context.Context, Merchant, value.ID) error
	Instruction(context.Context, value.ID) (CollectionInstruction, value.ID, error)
	Capture(context.Context, ProviderCredit, bool) error
}

type Collections struct {
	Store   CollectionStore
	Gateway PaymentGateway
	Flags   interface {
		Enabled(context.Context, string, value.ID, bool) (bool, error)
	}
	Entitlement interface {
		Check(context.Context, string, bool) error
	}
	Audit audit.Service
	Clock value.Clock
}

// A lapse preserves history. A provider can report a credit even after the
// switch goes off. Only an active school can apply that credit to a bill.
func (s Collections) enabled(ctx context.Context, unit value.ID) (bool, error) {
	if s.Flags == nil || s.Entitlement == nil {
		return false, FeeDependency
	}
	for _, key := range []string{FeesFlag, OnlineFlag} {
		on, err := s.Flags.Enabled(ctx, key, unit, false)
		if err != nil {
			return false, FeeDependency
		}
		if !on {
			return false, nil
		}
	}
	err := s.Entitlement.Check(ctx, "finance", true)
	if errors.Is(err, entitlement.ErrModuleReadOnly) || errors.Is(err, entitlement.ErrModuleNotActive) {
		return false, nil
	}
	if err != nil {
		return false, FeeDependency
	}
	return true, nil
}

func (s Collections) family(ctx context.Context) (Merchant, bool, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Family() || scope.Self || scope.Guardian == (value.ID{}) || scope.Unit == (value.ID{}) || len(scope.Units) > 0 {
		return Merchant{}, false, FeeNotFound
	}
	if s.Flags == nil || s.Entitlement == nil || s.Audit == nil {
		return Merchant{}, false, FeeDependency
	}
	unit := tenancy.UnitOnly(ctx)
	on, err := s.Flags.Enabled(unit, GuardianFeesFlag, scope.Unit, false)
	if err != nil {
		return Merchant{}, false, FeeDependency
	}
	if !on {
		return Merchant{}, false, FeeForbidden
	}
	if err = s.Entitlement.Check(unit, "finance", false); err != nil {
		return Merchant{}, false, FeeForbidden
	}
	return s.merchant(unit, scope.Unit)
}

func (s Collections) merchant(unit context.Context, id value.ID) (Merchant, bool, error) {
	if s.Gateway == nil {
		return Merchant{}, false, nil
	}
	m, ok := s.Gateway.Merchant(id)
	if !ok || m.Unit != id || m.Foundation == (value.ID{}) || m.Bank == (value.ID{}) || m.ID == (value.ID{}) || m.Lifetime <= 0 {
		return Merchant{}, false, nil
	}
	enabled, err := s.enabled(unit, id)
	return m, enabled, err
}

func (s Collections) Bills(ctx context.Context, cursor string) (ChildBills, error) {
	_, canPay, err := s.family(ctx)
	if err != nil {
		return ChildBills{}, err
	}
	page, err := s.Store.Bills(ctx, cursor)
	if err != nil {
		return ChildBills{}, err
	}
	if audit.RecordChildRead(ctx, s.Audit, "getChildBills") != nil {
		return ChildBills{}, FeeError("audit-unavailable")
	}
	page.CanPay = canPay
	return page, nil
}

func (s Collections) Create(ctx context.Context, in CollectionRequest, key string) (CollectionInstruction, error) {
	m, ok, err := s.family(ctx)
	if err != nil {
		return CollectionInstruction{}, err
	}
	if !ok {
		return CollectionInstruction{}, FeeReadOnly
	}
	if in.InvoiceID == (value.ID{}) || in.Version < 1 || (in.Channel != "va" && in.Channel != "qris") || len(key) < 1 || len(key) > 64 {
		return CollectionInstruction{}, FeeInvalid
	}
	id, err := s.Store.Request(ctx, in, key)
	if err != nil {
		return CollectionInstruction{}, err
	}
	if err = s.Store.Provision(ctx, m, id); err != nil {
		return CollectionInstruction{}, err
	}
	return s.Get(ctx, id)
}

func (s Collections) Get(ctx context.Context, id value.ID) (CollectionInstruction, error) {
	m, ok, err := s.family(ctx)
	if err != nil {
		return CollectionInstruction{}, err
	}
	out, binding, err := s.Store.Instruction(ctx, id)
	if err != nil {
		return CollectionInstruction{}, err
	}
	if audit.RecordChildRead(ctx, s.Audit, "getCollectionInstruction") != nil {
		return CollectionInstruction{}, FeeError("audit-unavailable")
	}
	if out.Status != "pending" {
		return out, nil
	}
	if !ok || m.ID != binding {
		out.Status = "changed"
		return out, nil
	}
	instrument, err := s.Gateway.Issue(ctx, GatewayOrder{ID: id, Binding: binding, Amount: out.Amount, Channel: out.Channel, ExpiresAt: out.ExpiresAt})
	if err != nil {
		return CollectionInstruction{}, GatewayUnavailable
	}
	out.VirtualAccount = instrument.Account
	out.QRCode = base64.StdEncoding.EncodeToString(instrument.QRCode)
	return out, nil
}

func (s Collections) Receive(ctx context.Context, binding value.ID, raw []byte, signature string) error {
	if s.Gateway == nil {
		return InvalidSignature
	}
	credit, err := s.Gateway.Verify(binding, raw, signature, s.Clock.Now())
	if err != nil || binding != credit.Merchant.ID || binding == (value.ID{}) || credit.Merchant.Unit == (value.ID{}) || credit.Merchant.Foundation == (value.ID{}) || credit.Amount <= 0 || credit.Amount > 100000000 {
		return InvalidSignature
	}
	allowed, err := s.enabled(tenancy.With(ctx, tenancy.Scope{Unit: credit.Merchant.Unit, Foundation: credit.Merchant.Foundation}), credit.Merchant.Unit)
	if err != nil {
		return err
	}
	return s.Store.Capture(ctx, credit, allowed)
}
