package http

import (
	"context"
	"errors"
	"fmt"
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

const problemPrefix = "https://cendekia.app/problems/"

// Console serves billing's tenant and console HTTP operations.
type Console struct {
	Reports     *application.ClientReports
	Invoices    *application.Invoices
	Signups     *application.Signups
	Tickets     application.TicketStore
	Questions   *application.Questions
	activations *application.Activations
	plans       *application.Plans
	tariffs     *application.Tariffs
	topUps      *application.TopUps
	reads       *application.CreditReads
}

func NewConsole(plans *application.Plans, tariffs *application.Tariffs, topUps *application.TopUps, reads *application.CreditReads) *Console {
	return &Console{plans: plans, tariffs: tariffs, topUps: topUps, reads: reads}
}

// RegisterContracts registers all billing tenant and console operations.
func (h *Console) RegisterContracts(c app.Contracts) {
	h.registerActivations(c)
	h.registerReports(c)
	h.registerSupport(c)
	h.registerQuestions(c)
	h.registerTenantReads(c)
	h.registerTenantTopUps(c)
	h.registerPlansAndTariffs(c)
	h.registerConsoleTopUps(c)
	h.registerInvoices(c)
	h.registerInvoiceWork(c)
	h.registerSignup(c)
	h.registerSignupReview(c)
}

func (h *Console) registerPlansAndTariffs(c app.Contracts) {
	app.Handle(c, "console", "billing.plan.read", huma.Operation{
		OperationID: "listPlans", Method: "GET", Path: "/console/plans",
		Summary: "List plans", Description: "Ordered by code.",
	}, h.listPlans)

	app.Handle(c, "console", "billing.plan.create", huma.Operation{
		OperationID: "createPlan", Method: "POST", Path: "/console/plans",
		Summary: "Create plan", Description: "Problems: plan-exists.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The new plan."},
	}, h.createPlan)

	app.Handle(c, "console", "billing.plan.update", huma.Operation{
		OperationID: "updatePlan", Method: "PATCH", Path: "/console/plans/{planId}",
		Summary: "Update plan", Description: "Problems: plan-in-use, plan-not-found.",
		Errors:      []int{409, 412, 428},
		RequestBody: &huma.RequestBody{Description: "The fields to change."},
	}, h.updatePlan)

	app.Handle(c, "console", "billing.tariff.read", huma.Operation{
		OperationID: "listCreditTariffHistory", Method: "GET", Path: "/console/tariffs",
		Summary: "List tariff history", Description: "By service, newest effective date first, then ID.",
	}, h.listCreditTariffHistory)

	app.Handle(c, "console", "billing.tariff.create", huma.Operation{
		OperationID: "createCreditTariff", Method: "POST", Path: "/console/tariffs",
		Summary: "Create tariff", Description: "Problems: effective-date-passed, tariff-exists.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The service's next tariff."},
	}, h.createCreditTariff)
}

func (h *Console) listPlans(ctx context.Context, in *PageParams) (*result[PlanPage], error) {
	page, err := h.plans.List(consoleContext(ctx), in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapPlanError(err)
	}
	items := make([]Plan, 0, len(page.Items))
	for _, p := range page.Items {
		items = append(items, toHTTPPlan(p))
	}
	out := PlanPage{Items: items}
	if page.NextCursor != "" {
		next := page.NextCursor
		out.NextCursor = &next
	}
	return &result[PlanPage]{Body: out}, nil
}

func (h *Console) createPlan(ctx context.Context, in *createPlanInput) (*result[Plan], error) {
	active := true
	if in.Body.Active != nil {
		active = *in.Body.Active
	}
	created, err := h.plans.Create(consoleContext(ctx), application.CreatePlanInput{
		Code:                in.Body.Code,
		Name:                in.Body.Name,
		Term:                in.Body.Term,
		RatePerStudentMonth: value.Rupiah(in.Body.RatePerStudentMonth),
		TermMultiplierBP:    in.Body.TermMultiplierBP,
		UnitFloorMonth:      value.Rupiah(in.Body.UnitFloorMonth),
		OnboardingFee:       value.Rupiah(in.Body.OnboardingFee),
		Active:              active,
		Published:           in.Body.Published,
	})
	if err != nil {
		return nil, mapPlanError(err)
	}
	return &result[Plan]{Body: toHTTPPlan(created)}, nil
}

func (h *Console) updatePlan(ctx context.Context, in *updatePlanInput) (*result[Plan], error) {
	version, err := parseIfMatch(in.IfMatch)
	if err != nil {
		return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
	}
	patch := domain.PlanPatch{
		Name:             in.Body.Name,
		Active:           in.Body.Active,
		Published:        in.Body.Published,
		Term:             in.Body.Term,
		TermMultiplierBP: in.Body.TermMultiplierBP,
	}
	if in.Body.RatePerStudentMonth != nil {
		v := value.Rupiah(*in.Body.RatePerStudentMonth)
		patch.RatePerStudentMonth = &v
	}
	if in.Body.UnitFloorMonth != nil {
		v := value.Rupiah(*in.Body.UnitFloorMonth)
		patch.UnitFloorMonth = &v
	}
	if in.Body.OnboardingFee != nil {
		v := value.Rupiah(*in.Body.OnboardingFee)
		patch.OnboardingFee = &v
	}
	updated, err := h.plans.Update(consoleContext(ctx), in.PlanID, version, patch)
	if err != nil {
		return nil, mapPlanError(err)
	}
	return &result[Plan]{Body: toHTTPPlan(updated)}, nil
}

func (h *Console) listCreditTariffHistory(ctx context.Context, in *listTariffHistoryInput) (*result[CreditTariffPage], error) {
	page, err := h.tariffs.List(consoleContext(ctx), domain.Feature(in.Feature), in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapTariffError(err)
	}
	items := make([]CreditTariff, 0, len(page.Items))
	for _, t := range page.Items {
		items = append(items, toHTTPTariff(t))
	}
	out := CreditTariffPage{Items: items}
	if page.NextCursor != "" {
		next := page.NextCursor
		out.NextCursor = &next
	}
	return &result[CreditTariffPage]{Body: out}, nil
}

func (h *Console) createCreditTariff(ctx context.Context, in *createTariffInput) (*result[CreditTariff], error) {
	effectiveFrom, err := value.ParseDate(in.Body.EffectiveFrom)
	if err != nil {
		return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
	}
	created, err := h.tariffs.Create(consoleContext(ctx), application.CreateTariffInput{
		Feature:       domain.Feature(in.Body.Feature),
		UnitLabel:     in.Body.UnitLabel,
		UnitPrice:     value.Rupiah(in.Body.UnitPrice),
		EffectiveFrom: effectiveFrom,
	})
	if err != nil {
		return nil, mapTariffError(err)
	}
	return &result[CreditTariff]{Body: toHTTPTariff(created)}, nil
}

func consoleContext(ctx context.Context) context.Context {
	ctx = tenancy.WithConsole(ctx)
	if _, ok := tenancy.ActorFrom(ctx); !ok {
		if sub, ok := tenancy.SubjectFrom(ctx); ok {
			ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorUser, Subject: sub})
		}
	}
	return ctx
}

func parseIfMatch(raw string) (int32, error) {
	trimmed := strings.TrimPrefix(strings.TrimSuffix(raw, `"`), `"`)
	v, err := strconv.ParseInt(trimmed, 10, 32)
	if err != nil || v < 1 {
		return 0, fmt.Errorf("%w: invalid If-Match", domain.ErrInvalidPlan)
	}
	return int32(v), nil
}

func toHTTPPlan(p domain.Plan) Plan {
	return Plan{
		ID:                  p.ID,
		Code:                p.Code,
		Name:                p.Name,
		Term:                p.Term,
		RatePerStudentMonth: int64(p.RatePerStudentMonth),
		TermMultiplierBP:    p.TermMultiplierBP,
		UnitFloorMonth:      int64(p.UnitFloorMonth),
		OnboardingFee:       int64(p.OnboardingFee),
		Active:              p.Active,
		Published:           p.Published,
		Version:             p.Version,
	}
}

func toHTTPTariff(t domain.CreditTariff) CreditTariff {
	return CreditTariff{
		ID:            t.ID,
		Feature:       string(t.Feature),
		UnitLabel:     t.UnitLabel,
		UnitPrice:     int64(t.UnitPrice),
		EffectiveFrom: t.EffectiveFrom.String(),
	}
}

func namedProblem(status int, code, title string, err error) huma.StatusError {
	p := &app.ProblemDetails{Type: problemPrefix + code, Title: title, Status: status}
	if err != nil {
		p.Detail = err.Error()
	}
	return p
}

func mapPlanError(err error) error {
	var vc domain.VersionConflictError
	switch {
	case errors.As(err, &vc):
		return &app.VersionConflict{
			ProblemDetails: app.ProblemDetails{
				Type:   problemPrefix + "version-conflict",
				Title:  "Data sudah berubah, muat ulang halaman",
				Status: nethttp.StatusPreconditionFailed,
				Detail: err.Error(),
			},
			CurrentVersion: vc.CurrentVersion,
		}
	case errors.Is(err, domain.ErrPlanExists):
		return namedProblem(nethttp.StatusConflict, "plan-exists", "Kode paket sudah dipakai", err)
	case errors.Is(err, domain.ErrPlanInUse):
		return namedProblem(nethttp.StatusConflict, "plan-in-use", "Paket sudah dipakai langganan; buat paket baru", err)
	case errors.Is(err, domain.ErrPlanNotFound):
		return namedProblem(nethttp.StatusNotFound, "plan-not-found", "Paket tidak ditemukan", err)
	case errors.Is(err, domain.ErrInvalidCursor):
		return app.Problem(nethttp.StatusBadRequest, "Halaman daftar paket tidak dikenal, muat ulang daftarnya", err)
	case errors.Is(err, domain.ErrInvalidPlan):
		return app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
	default:
		return err
	}
}

func mapTariffError(err error) error {
	switch {
	case errors.Is(err, domain.ErrEffectiveDatePassed):
		return namedProblem(nethttp.StatusUnprocessableEntity, "effective-date-passed", "Tanggal berlaku harus setelah hari ini", err)
	case errors.Is(err, domain.ErrTariffExists):
		return namedProblem(nethttp.StatusConflict, "tariff-exists", "Tarif layanan ini untuk tanggal tersebut sudah ada", err)
	case errors.Is(err, domain.ErrInvalidCursor):
		return app.Problem(nethttp.StatusBadRequest, "Halaman daftar tarif tidak dikenal, muat ulang daftarnya", err)
	case errors.Is(err, domain.ErrInvalidTariff):
		return app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
	default:
		return err
	}
}
