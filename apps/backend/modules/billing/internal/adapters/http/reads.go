package http

import (
	"context"
	"errors"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

func (h *Console) registerTenantReads(c app.Contracts) {
	app.Handle(c, "unit", "billing.plan.read", huma.Operation{
		OperationID: "lookupPlan", Method: "GET", Path: "/plans/lookup",
		Summary: "Look up plan by code", Description: "The plan an agreement names. Problems: plan-not-found.",
	}, h.lookupPlan)

	app.Handle(c, "unit", "billing.plan.read", huma.Operation{
		OperationID: "getPlan", Method: "GET", Path: "/plans/{planId}",
		Summary: "Get plan", Description: "Problems: plan-not-found.",
	}, h.getPlan)

	app.Handle(c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "getCreditBalance", Method: "GET", Path: "/credits/balance",
		Summary: "Get credit balance", Description: "The foundation's balance; zero before its first top-up.",
	}, h.getCreditBalance)

	app.Handle(c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "listCreditEntries", Method: "GET", Path: "/credits/entries",
		Summary: "List credit entries", Description: "Newest first, then ID. Funding entries and the spending " +
			"entries of units the caller may read.",
	}, h.listCreditEntries)

	app.Handle(c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "getCreditUsage", Method: "GET", Path: "/credits/usage",
		Summary: "Get monthly credit usage", Description: "Per service, in total and per readable unit. Problems: invalid-month.",
	}, h.getCreditUsage)

	app.Handle(c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "listCreditTariffs", Method: "GET", Path: "/credits/tariffs",
		Summary: "List current tariffs", Description: "Each service with its tariff today and the next one.",
	}, h.listCreditTariffs)
}

func (h *Console) lookupPlan(ctx context.Context, in *lookupPlanInput) (*result[Plan], error) {
	p, err := h.plans.ByCode(ctx, in.Code)
	if err != nil {
		return nil, mapPlanError(err)
	}
	return &result[Plan]{Body: toHTTPPlan(p)}, nil
}

func (h *Console) getPlan(ctx context.Context, in *PlanPath) (*result[Plan], error) {
	p, err := h.plans.ByID(ctx, in.PlanID)
	if err != nil {
		return nil, mapPlanError(err)
	}
	return &result[Plan]{Body: toHTTPPlan(p)}, nil
}

func (h *Console) getCreditBalance(ctx context.Context, _ *struct{}) (*result[CreditBalance], error) {
	bal, err := h.reads.Balance(ctx)
	if err != nil {
		return nil, mapTenantReadError(err)
	}
	return &result[CreditBalance]{Body: toHTTPCreditBalance(bal)}, nil
}

func (h *Console) listCreditEntries(ctx context.Context, in *EntryFilter) (*result[CreditEntryPage], error) {
	filter := domain.CreditEntryFilter{
		Feature: domain.Feature(in.Feature),
		Kind:    in.Kind,
	}
	if in.From != "" {
		d, err := value.ParseDate(in.From)
		if err != nil {
			return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
		}
		filter.From = &d
	}
	if in.To != "" {
		d, err := value.ParseDate(in.To)
		if err != nil {
			return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
		}
		filter.To = &d
	}
	page, err := h.reads.Entries(ctx, filter, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapTenantReadError(err)
	}
	items := make([]CreditEntry, 0, len(page.Items))
	for _, e := range page.Items {
		items = append(items, toHTTPCreditEntry(e))
	}
	out := CreditEntryPage{Items: items}
	if page.NextCursor != "" {
		next := page.NextCursor
		out.NextCursor = &next
	}
	return &result[CreditEntryPage]{Body: out}, nil
}

func (h *Console) getCreditUsage(ctx context.Context, in *usageInput) (*result[CreditUsage], error) {
	usage, err := h.reads.Usage(ctx, in.Month)
	if err != nil {
		return nil, mapTenantReadError(err)
	}
	return &result[CreditUsage]{Body: toHTTPCreditUsage(usage)}, nil
}

func (h *Console) listCreditTariffs(ctx context.Context, _ *struct{}) (*result[ServiceTariffList], error) {
	items, err := h.tariffs.CurrentAndNext(ctx)
	if err != nil {
		return nil, mapTariffError(err)
	}
	out := make([]ServiceTariff, 0, len(items))
	for _, st := range items {
		item := ServiceTariff{Feature: string(st.Feature)}
		if st.Current != nil {
			t := toHTTPTariff(*st.Current)
			item.Current = &t
		}
		if st.Next != nil {
			t := toHTTPTariff(*st.Next)
			item.Next = &t
		}
		out = append(out, item)
	}
	return &result[ServiceTariffList]{Body: ServiceTariffList{Items: out}}, nil
}

func toHTTPCreditUsage(u domain.CreditUsage) CreditUsage {
	services := make([]ServiceUsage, 0, len(u.Services))
	for _, s := range u.Services {
		units := make([]UnitUsage, 0, len(s.Units))
		for _, unit := range s.Units {
			units = append(units, UnitUsage{
				UnitID:   unit.UnitID,
				Quantity: unit.Quantity,
				Amount:   int64(unit.Amount),
			})
		}
		services = append(services, ServiceUsage{
			Feature:  string(s.Feature),
			Quantity: s.Quantity,
			Amount:   int64(s.Amount),
			Units:    units,
		})
	}
	return CreditUsage{Month: u.Month, Services: services}
}

func mapTenantReadError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidMonth):
		return namedProblem(nethttp.StatusUnprocessableEntity, "invalid-month", "Bulan tidak valid", err)
	default:
		return mapTopUpError(err)
	}
}
