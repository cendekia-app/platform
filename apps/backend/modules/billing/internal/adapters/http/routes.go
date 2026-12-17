// Package http is billing's HTTP adapter. The operations are contract stubs
// until their stories land (spec 0032 ST-75.2 onwards); each returns 501
// behind its permission.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type result[T any] struct{ Body T }

type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

// CreationHeaders carries the key that makes a create safe to retry.
type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

// VersionHeaders carries the version a change was made against.
type VersionHeaders struct {
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"([1-9][0-9]{0,8}|1[0-9]{9}|20[0-9]{8}|21[0-3][0-9]{7}|214[0-6][0-9]{6}|2147[0-3][0-9]{5}|21474[0-7][0-9]{4}|214748[0-2][0-9]{3}|2147483[0-5][0-9]{2}|21474836[0-3][0-9]|214748364[0-7])\"$" doc:"Quoted record version, 1 to 2147483647."`
}

// Resolve distinguishes an absent version from an invalid version.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type lookupPlanInput struct {
	Code string `query:"code" required:"true" pattern:"^[a-z0-9_]{2,40}$" maxLength:"40" doc:"The plan code an agreement names."`
}

type PlanPath struct {
	PlanID value.ID `path:"planId" format:"uuid" maxLength:"36" doc:"Plan ID."`
}

type EntryFilter struct {
	PageParams
	Feature string `query:"feature" enum:"ai,whatsapp,sms" doc:"Only entries of this service."`
	Kind    string `query:"kind" enum:"topup,adjustment,reserve,consume,release" doc:"Only entries of this kind."`
	From    string `query:"from" format:"date" maxLength:"10" doc:"First day, inclusive, in Asia/Jakarta."`
	To      string `query:"to" format:"date" maxLength:"10" doc:"Last day, inclusive, in Asia/Jakarta."`
}

type usageInput struct {
	Month string `query:"month" required:"true" maxLength:"7" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"YYYY-MM; invalid-month when it is not a calendar month."`
}

type listTopUpsInput struct {
	PageParams
	Status string `query:"status" enum:"pending,verified,rejected,cancelled" doc:"Only requests in this status."`
}

type createTopUpRequestInput struct {
	CreationHeaders
	Body CreateTopUpRequest
}

type TopUpRequestPath struct {
	TopUpRequestID value.ID `path:"topUpRequestId" format:"uuid" maxLength:"36" doc:"Top-up request ID."`
}

type createPlanInput struct {
	CreationHeaders
	Body CreatePlan
}

type updatePlanInput struct {
	PlanPath
	VersionHeaders
	Body UpdatePlan
}

type listTariffHistoryInput struct {
	PageParams
	Feature string `query:"feature" enum:"ai,whatsapp,sms" doc:"Only tariffs of this service."`
}

type createTariffInput struct {
	CreationHeaders
	Body CreateCreditTariff
}

type listConsoleTopUpsInput struct {
	PageParams
	Status       string `query:"status" enum:"pending,verified,rejected,cancelled" default:"pending" doc:"Only requests in this status."`
	FoundationID string `query:"foundationId" format:"uuid" maxLength:"36" doc:"Only this foundation's requests."`
}

type verifyTopUpInput struct {
	TopUpRequestPath
	CreationHeaders
	Body VerifyTopUpRequest
}

type rejectTopUpInput struct {
	TopUpRequestPath
	Body RejectTopUpRequest
}

type FoundationPath struct {
	FoundationID value.ID `path:"foundationId" format:"uuid" maxLength:"36" doc:"Foundation ID."`
}

type createTopUpInput struct {
	FoundationPath
	CreationHeaders
	Body VerifyTopUpRequest
}

type createAdjustmentInput struct {
	FoundationPath
	CreationHeaders
	Body CreateCreditAdjustment
}

type listConsoleEntriesInput struct {
	FoundationPath
	EntryFilter
}

type updateAlertInput struct {
	FoundationPath
	VersionHeaders
	Body UpdateCreditAlert
}

// RegisterContracts describes the billing operations of spec 0032 without enabling them.
func RegisterContracts(c app.Contracts) {
	app.Stub[lookupPlanInput, result[Plan]](c, "unit", "billing.plan.read", huma.Operation{
		OperationID: "lookupPlan", Method: "GET", Path: "/plans/lookup",
		Summary: "Look up plan by code", Description: "The plan an agreement names. Problems: plan-not-found.",
	})
	app.Stub[PlanPath, result[Plan]](c, "unit", "billing.plan.read", huma.Operation{
		OperationID: "getPlan", Method: "GET", Path: "/plans/{planId}",
		Summary: "Get plan", Description: "Problems: plan-not-found.",
	})
	app.Stub[struct{}, result[CreditBalance]](c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "getCreditBalance", Method: "GET", Path: "/credits/balance",
		Summary: "Get credit balance", Description: "The foundation's balance; zero before its first top-up.",
	})
	app.Stub[EntryFilter, result[CreditEntryPage]](c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "listCreditEntries", Method: "GET", Path: "/credits/entries",
		Summary: "List credit entries", Description: "Newest first, then ID. Funding entries and the spending " +
			"entries of units the caller may read.",
	})
	app.Stub[usageInput, result[CreditUsage]](c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "getCreditUsage", Method: "GET", Path: "/credits/usage",
		Summary: "Get monthly credit usage", Description: "Per service, in total and per readable unit. Problems: invalid-month.",
	})
	app.Stub[struct{}, result[ServiceTariffList]](c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "listCreditTariffs", Method: "GET", Path: "/credits/tariffs",
		Summary: "List current tariffs", Description: "Each service with its tariff today and the next one.",
	})
	app.Stub[listTopUpsInput, result[TopUpRequestPage]](c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "listTopUpRequests", Method: "GET", Path: "/credits/top-up-requests",
		Summary: "List top-up requests", Description: "Newest request first, then ID.",
	})
	app.Stub[createTopUpRequestInput, result[TopUpRequest]](c, "unit", "billing.topup.create", huma.Operation{
		OperationID: "createTopUpRequest", Method: "POST", Path: "/credits/top-up-requests",
		Summary: "Request a top-up", Description: "Records a pending request; no balance changes. " +
			"Problems: too-many-pending-topups.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The amount to transfer."},
	})
	app.Stub[TopUpRequestPath, result[TopUpRequest]](c, "unit", "billing.topup.create", huma.Operation{
		OperationID: "cancelTopUpRequest", Method: "POST", Path: "/credits/top-up-requests/{topUpRequestId}/cancel",
		Summary: "Cancel a top-up request", Description: "Only a pending request. Problems: topup-already-decided.",
		Errors: []int{409},
	})
	registerConsole(c)
}

func registerConsole(c app.Contracts) {
	app.Stub[PageParams, result[PlanPage]](c, "console", "billing.plan.read", huma.Operation{
		OperationID: "listPlans", Method: "GET", Path: "/console/plans",
		Summary: "List plans", Description: "Ordered by code.",
	})
	app.Stub[createPlanInput, result[Plan]](c, "console", "billing.plan.create", huma.Operation{
		OperationID: "createPlan", Method: "POST", Path: "/console/plans",
		Summary: "Create plan", Description: "Problems: plan-exists.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The new plan."},
	})
	app.Stub[updatePlanInput, result[Plan]](c, "console", "billing.plan.update", huma.Operation{
		OperationID: "updatePlan", Method: "PATCH", Path: "/console/plans/{planId}",
		Summary: "Update plan", Description: "Problems: plan-in-use, plan-not-found.",
		Errors:      []int{409, 412, 428},
		RequestBody: &huma.RequestBody{Description: "The fields to change."},
	})
	app.Stub[listTariffHistoryInput, result[CreditTariffPage]](c, "console", "billing.tariff.read", huma.Operation{
		OperationID: "listCreditTariffHistory", Method: "GET", Path: "/console/tariffs",
		Summary: "List tariff history", Description: "By service, newest effective date first, then ID.",
	})
	app.Stub[createTariffInput, result[CreditTariff]](c, "console", "billing.tariff.create", huma.Operation{
		OperationID: "createCreditTariff", Method: "POST", Path: "/console/tariffs",
		Summary: "Create tariff", Description: "Problems: effective-date-passed, tariff-exists.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The service's next tariff."},
	})
	app.Stub[listConsoleTopUpsInput, result[ConsoleTopUpRequestPage]](c, "console", "billing.topup.verify", huma.Operation{
		OperationID: "listConsoleTopUpRequests", Method: "GET", Path: "/console/top-up-requests",
		Summary: "List top-up requests to verify", Description: "Oldest request first, then ID.",
	})
	app.Stub[verifyTopUpInput, result[TopUpRequest]](c, "console", "billing.topup.verify", huma.Operation{
		OperationID: "verifyTopUpRequest", Method: "POST", Path: "/console/top-up-requests/{topUpRequestId}/verify",
		Summary: "Verify a top-up request", Description: "Records the transfer and funds the balance in one " +
			"transaction. Problems: topup-already-decided, bank-reference-used.",
		Errors:      []int{409},
		RequestBody: &huma.RequestBody{Description: "The transfer that arrived."},
	})
	app.Stub[rejectTopUpInput, result[TopUpRequest]](c, "console", "billing.topup.verify", huma.Operation{
		OperationID: "rejectTopUpRequest", Method: "POST", Path: "/console/top-up-requests/{topUpRequestId}/reject",
		Summary: "Reject a top-up request", Description: "No balance changes. Problems: topup-already-decided.",
		Errors:      []int{409},
		RequestBody: &huma.RequestBody{Description: "Why the request is rejected."},
	})
	app.Stub[createTopUpInput, result[CreditEntry]](c, "console", "billing.topup.verify", huma.Operation{
		OperationID: "createTopUp", Method: "POST", Path: "/console/foundations/{foundationId}/top-ups",
		Summary: "Record a top-up without a request", Description: "Returns the topup entry. " +
			"Problems: bank-reference-used, foundation-not-found.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The transfer that arrived."},
	})
	app.Stub[createAdjustmentInput, result[CreditEntry]](c, "console", "billing.credit.adjust", huma.Operation{
		OperationID: "createCreditAdjustment", Method: "POST", Path: "/console/foundations/{foundationId}/adjustments",
		Summary: "Correct a balance", Description: "Returns the adjustment entry. Problems: adjustment-exceeds-available.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "The correction and its reason."},
	})
	app.Stub[FoundationPath, result[CreditBalance]](c, "console", "billing.credit.adjust", huma.Operation{
		OperationID: "getConsoleCreditBalance", Method: "GET", Path: "/console/foundations/{foundationId}/credits",
		Summary: "Get a foundation's credit balance", Description: "Zero before its first top-up.",
	})
	app.Stub[listConsoleEntriesInput, result[CreditEntryPage]](c, "console", "billing.credit.adjust", huma.Operation{
		OperationID: "listConsoleCreditEntries", Method: "GET", Path: "/console/foundations/{foundationId}/credits/entries",
		Summary: "List a foundation's credit entries", Description: "Newest first, then ID.",
	})
	app.Stub[updateAlertInput, result[CreditBalance]](c, "console", "billing.credit.adjust", huma.Operation{
		OperationID: "updateCreditAlert", Method: "PATCH", Path: "/console/foundations/{foundationId}/credits",
		Summary: "Set the low-balance alert", Description: "Against the balance's version.",
		Errors:      []int{412, 428},
		RequestBody: &huma.RequestBody{Description: "The new threshold."},
	})
}
