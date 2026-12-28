package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type trialProvider struct {
	m      a.Merchant
	issued int
}

func (g *trialProvider) Report(context.Context, value.ID, value.Date) (a.ProviderReport, error) {
	return a.ProviderReport{}, a.GatewayUnavailable
}
func (g *trialProvider) Merchant(unit value.ID) (a.Merchant, bool) { return g.m, unit == g.m.Unit }
func (g *trialProvider) Issue(context.Context, a.GatewayOrder) (a.Instrument, error) {
	g.issued++
	return a.Instrument{Account: "UJI-1"}, nil
}
func (g *trialProvider) Verify(id value.ID, _ []byte, signature string, _ time.Time) (a.ProviderCredit, error) {
	if signature != "valid" {
		return a.ProviderCredit{}, a.InvalidSignature
	}
	return a.ProviderCredit{Merchant: g.m, Amount: 200}, nil
}

type trialRules struct {
	off   string
	lapse bool
}

func (p *trialRules) Enabled(_ context.Context, key string, _ value.ID, _ bool) (bool, error) {
	return p.off != key, nil
}
func (p *trialRules) Check(_ context.Context, _ string, write bool) error {
	if write && p.lapse {
		return entitlement.ErrModuleReadOnly
	}
	return nil
}

type trialStore struct {
	binding                      value.ID
	requested, captured, applied bool
}

func (s *trialStore) Bills(context.Context, string) (a.ChildBills, error) { return a.ChildBills{}, nil }
func (s *trialStore) Request(context.Context, a.CollectionRequest, string) (value.ID, error) {
	s.requested = true
	return value.NewID(), nil
}
func (s *trialStore) Provision(context.Context, a.Merchant, value.ID) error { return nil }
func (s *trialStore) Instruction(_ context.Context, id value.ID) (a.CollectionInstruction, value.ID, error) {
	return a.CollectionInstruction{ID: id, Status: "pending", Channel: "va"}, s.binding, nil
}
func (s *trialStore) Capture(_ context.Context, _ a.ProviderCredit, allowed bool) error {
	s.captured, s.applied = true, allowed
	return nil
}

func TestCollectionAccess(t *testing.T) {
	m := a.Merchant{ID: value.NewID(), Foundation: value.NewID(), Unit: value.NewID(), Bank: value.NewID(), Lifetime: time.Hour}
	own := tenancy.Scope{Unit: m.Unit, Child: value.NewID(), Guardian: value.NewID()}
	in := a.CollectionRequest{InvoiceID: value.NewID(), Version: 1, Channel: "va"}
	for _, tc := range []struct {
		name, off             string
		lapse, history, write bool
	}{
		{"active", "", false, true, true}, {"offline", a.OnlineFlag, false, true, false}, {"fees", a.FeesFlag, false, true, false}, {"hidden", a.GuardianFeesFlag, false, false, false}, {"lapsed", "", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tenancy.With(t.Context(), own)
			rules := &trialRules{off: tc.off, lapse: tc.lapse}
			store := &trialStore{binding: m.ID}
			provider := &trialProvider{m: m}
			log := &readLog{}
			service := a.Collections{Store: store, Gateway: provider, Flags: rules, Entitlement: rules, Audit: log, Clock: value.FixedClock{}}
			page, err := service.Bills(ctx, "")
			if (err == nil) != tc.history || page.CanPay != tc.write {
				t.Fatal("bill history", err)
			}
			out, err := service.Create(ctx, in, "retry")
			if (err == nil) != tc.write || store.requested != tc.write || (out.VirtualAccount != "") != tc.write {
				t.Fatal("instruction", err)
			}
			if err := service.Receive(t.Context(), m.ID, nil, "bad"); !errors.Is(err, a.InvalidSignature) || store.captured {
				t.Fatal("signature")
			}
			if err := service.Receive(t.Context(), m.ID, nil, "valid"); err != nil || !store.captured || store.applied != (tc.write || tc.off == a.GuardianFeesFlag) {
				t.Fatal("credit", err)
			}
			for _, scope := range []tenancy.Scope{{Unit: m.Unit, Write: true}, {Unit: m.Unit, Child: own.Child, Self: true}, {Units: []value.ID{m.Unit}}} {
				if _, err := service.Get(tenancy.With(t.Context(), scope), value.NewID()); !errors.Is(err, a.FeeNotFound) {
					t.Fatal("wrong caller", err)
				}
			}
			if tc.write {
				log.err = errors.New("audit offline")
				if _, err := service.Get(ctx, value.NewID()); err == nil || provider.issued != 1 {
					t.Fatal("unaudited instruction")
				}
			}
		})
	}
}

type reportTrial struct {
	*trialProvider
	report a.ProviderReport
}

func (g reportTrial) Report(context.Context, value.ID, value.Date) (a.ProviderReport, error) {
	return g.report, nil
}

func TestReportBinding(t *testing.T) {
	m := a.Merchant{ID: value.NewID(), Bank: value.NewID(), Unit: value.NewID(), Foundation: value.NewID()}
	day, _ := value.ParseDate("2026-12-10")
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: m.Unit, Foundation: m.Foundation, Write: true})
	for _, change := range []string{"none", "bank", "binding", "currency", "day", "anotherUnit", "foundation", "reference", "lapsed"} {
		r := a.ProviderReport{Bank: m.Bank, Binding: m.ID, Currency: "IDR", Day: day}
		scope, _ := tenancy.From(ctx)
		switch change {
		case "bank":
			r.Bank = value.NewID()
		case "binding":
			r.Binding = value.NewID()
		case "currency":
			r.Currency = "USD"
		case "day":
			r.Day = day.AddDays(1)
		case "anotherUnit":
			scope.Unit = value.NewID()
		case "foundation":
			scope.Units = []value.ID{m.Unit}
		case "reference":
			r.Batches = []a.ProviderBatch{{Reference: "!"}}
		case "lapsed":
			scope.Write = false
		}
		g := reportTrial{&trialProvider{m: m}, r}
		_, err := a.ReadReport(tenancy.With(ctx, scope), g, day)
		if (err == nil) != (change == "none") {
			t.Fatal(change, err)
		}
	}
}
