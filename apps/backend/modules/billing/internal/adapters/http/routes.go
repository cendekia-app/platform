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

// registerTenantStubs describes the tenant billing operations of spec 0032
// until their stories land.
func registerTenantStubs(c app.Contracts) {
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
}
