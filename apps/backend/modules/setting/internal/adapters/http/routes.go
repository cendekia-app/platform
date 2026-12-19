// Package http is setting's HTTP adapter. The operations are contract stubs
// until their stories land; each returns 501 behind its permission.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// policyChangeMaxBytes caps a policy proposal body.
const policyChangeMaxBytes = 8 << 10

type result[T any] struct{ Body T }

type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

type VersionHeaders struct {
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Quoted record version."`
}

// Resolve distinguishes an absent version from an invalid version.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type listPoliciesInput struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"100" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
	Module string `query:"module" maxLength:"31" pattern:"^[a-z][a-z0-9]{1,30}$" doc:"Only keys of this module."`
	Key    string `query:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$" doc:"Only this key."`
}

type listChangesInput struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
	Key    string `query:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$" doc:"Only changes to this key."`
	Status string `query:"status" enum:"proposed,approved,rejected,withdrawn,superseded" doc:"Only changes in this status."`
}

type ChangePath struct {
	ChangeID value.ID `path:"changeId" format:"uuid" maxLength:"36" doc:"Policy change ID."`
}

type createChangeInput struct {
	CreationHeaders
	Body PolicyChangeCreate
}

type decideChangeInput struct {
	ChangePath
	Body PolicyDecision
}

type rejectChangeInput struct {
	ChangePath
	Body PolicyRejection
}

type listFieldsInput struct {
	Limit  int32               `query:"limit" minimum:"1" maximum:"200" default:"100" doc:"Maximum records per page."`
	Cursor string              `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
	Entity string              `query:"entity" required:"true" enum:"student,guardian,staff" doc:"The record the fields belong to."`
	Active server.OptionalBool `query:"active" doc:"Only active or only archived fields; absent means both."`
}

type FieldPath struct {
	FieldID value.ID `path:"fieldId" format:"uuid" maxLength:"36" doc:"Custom field ID."`
}

type createFieldInput struct {
	CreationHeaders
	Body CustomFieldCreate
}

type updateFieldInput struct {
	FieldPath
	VersionHeaders
	Body CustomFieldUpdate
}

type listSeriesInput struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

type SeriesPath struct {
	SeriesID value.ID `path:"seriesId" format:"uuid" maxLength:"36" doc:"Number series ID."`
}

type updateSeriesInput struct {
	SeriesPath
	VersionHeaders
	Body NumberSeriesUpdate
}

type listIssuedInput struct {
	SeriesPath
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"200" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
	Period string `query:"period" required:"true" maxLength:"7" pattern:"^([0-9]{4}(-[0-9]{2})?|all)$" doc:"The series period, e.g. 2027, 2027-03 or all."`
}

// RegisterContracts describes the setting operations without enabling them.
func RegisterContracts(c app.Contracts) {
	registerPolicies(c)
	registerCustomFields(c)
	registerNumberSeries(c)
}

func registerPolicies(c app.Contracts) {
	app.Stub[listPoliciesInput, result[PolicyList]](c, "unit", "setting.policy.read", huma.Operation{
		OperationID: "listPolicies", Method: "GET", Path: "/policies",
		Summary: "Daftar kebijakan", Description: "Every registered key with the value in force today, ordered by key.",
	})
	app.Stub[listChangesInput, result[PolicyChangeList]](c, "unit", "setting.policy.read", huma.Operation{
		OperationID: "listPolicyChanges", Method: "GET", Path: "/policy-changes",
		Summary: "Daftar usulan perubahan kebijakan", Description: "Newest first, then ID.",
	})
	app.Stub[ChangePath, result[PolicyChange]](c, "unit", "setting.policy.read", huma.Operation{
		OperationID: "getPolicyChange", Method: "GET", Path: "/policy-changes/{changeId}",
		Summary: "Detail usulan perubahan kebijakan", Description: "One change with its decision.",
	})
	app.Stub[createChangeInput, result[PolicyChange]](c, "unit", "setting.policy.propose", huma.Operation{
		OperationID: "createPolicyChange", Method: "POST", Path: "/policy-changes",
		Summary: "Usulkan perubahan kebijakan", DefaultStatus: 201, Errors: []int{409, 413},
		Description: "A money policy waits for approval; any other applies as approved. The body is at most 8 KiB. " +
			"Problems: unknown-policy, invalid-policy-value, effective-date-passed, change-pending.",
		// The largest valid value (50 denominations and a 500-character reason) is under 8 KiB. The cap also bounds
		// Huma's uniqueItems pass, which runs before maxItems stops an oversized array.
		MaxBodyBytes: policyChangeMaxBytes,
		RequestBody:  &huma.RequestBody{Description: "The key, its new value and when it applies."},
	})
	app.Stub[decideChangeInput, result[PolicyChange]](c, "unit", "setting.policy.approve", huma.Operation{
		OperationID: "approvePolicyChange", Method: "POST", Path: "/policy-changes/{changeId}/approve",
		Summary: "Setujui perubahan kebijakan", Errors: []int{409},
		Description: "Problems: same-person, effective-date-passed, already-decided.",
		RequestBody: &huma.RequestBody{Description: "An optional note."},
	})
	app.Stub[rejectChangeInput, result[PolicyChange]](c, "unit", "setting.policy.approve", huma.Operation{
		OperationID: "rejectPolicyChange", Method: "POST", Path: "/policy-changes/{changeId}/reject",
		Summary: "Tolak perubahan kebijakan", Description: "A note is required. Problems: already-decided.", Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "Why it is rejected."},
	})
	app.Stub[ChangePath, result[PolicyChange]](c, "unit", "setting.policy.propose", huma.Operation{
		OperationID: "withdrawPolicyChange", Method: "POST", Path: "/policy-changes/{changeId}/withdraw",
		Summary: "Tarik usulan perubahan kebijakan", Description: "The proposer only. Problems: already-decided.", Errors: []int{409},
	})
}

func registerCustomFields(c app.Contracts) {
	app.Stub[listFieldsInput, result[CustomFieldList]](c, "unit", "setting.custom_field.read", huma.Operation{
		OperationID: "listCustomFields", Method: "GET", Path: "/custom-fields",
		Summary: "Daftar kolom tambahan", Description: "Ordered by position, then ID.",
	})
	app.Stub[createFieldInput, result[CustomField]](c, "unit", "setting.custom_field.create", huma.Operation{
		OperationID: "createCustomField", Method: "POST", Path: "/custom-fields",
		Summary: "Buat kolom tambahan", Description: "Problems: field-key-taken, field-limit-reached.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The new field."},
	})
	app.Stub[updateFieldInput, result[CustomField]](c, "unit", "setting.custom_field.update", huma.Operation{
		OperationID: "updateCustomField", Method: "PATCH", Path: "/custom-fields/{fieldId}",
		Summary: "Ubah kolom tambahan", Description: "Problems: field-change-not-allowed.", Errors: []int{412, 428},
		RequestBody: &huma.RequestBody{Description: "The changed fields."},
	})
	app.Stub[FieldPath, result[CustomField]](c, "unit", "setting.custom_field.update", huma.Operation{
		OperationID: "archiveCustomField", Method: "POST", Path: "/custom-fields/{fieldId}/archive",
		Summary: "Arsipkan kolom tambahan", Description: "Stored values stay. Problems: already-archived.", Errors: []int{409},
	})
}

func registerNumberSeries(c app.Contracts) {
	app.Stub[listSeriesInput, result[NumberSeriesList]](c, "unit", "setting.numbering.read", huma.Operation{
		OperationID: "listNumberSeries", Method: "GET", Path: "/number-series",
		Summary: "Daftar seri penomoran", Description: "Ordered by code.",
	})
	app.Stub[updateSeriesInput, result[NumberSeries]](c, "unit", "setting.numbering.update", huma.Operation{
		OperationID: "updateNumberSeries", Method: "PATCH", Path: "/number-series/{seriesId}",
		Summary: "Ubah seri penomoran", Description: "Problems: invalid-number-format, series-in-use.",
		Errors:      []int{409, 412, 428},
		RequestBody: &huma.RequestBody{Description: "The changed fields."},
	})
	app.Stub[listIssuedInput, result[IssuedNumberList]](c, "unit", "setting.numbering.read", huma.Operation{
		OperationID: "listIssuedNumbers", Method: "GET", Path: "/number-series/{seriesId}/issued",
		Summary: "Daftar nomor yang terbit", Description: "Ordered by sequence.",
	})
}
