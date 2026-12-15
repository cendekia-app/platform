// Package http is privacy's HTTP adapter. The operations are contract stubs
// until their stories land; each returns 501 behind its permission.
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

type listPurposesInput struct {
	Limit  int32        `query:"limit" minimum:"1" maximum:"200" default:"100" doc:"Maximum records per page."`
	Cursor string       `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
	Active OptionalBool `query:"active" doc:"Only active or only inactive purposes; absent means both."`
}

type listDecisionsInput struct {
	PageParams
	StudentID  string `query:"studentId" format:"uuid" maxLength:"36" doc:"Only decisions about this child."`
	GuardianID string `query:"guardianId" format:"uuid" maxLength:"36" doc:"Only decisions by this guardian."`
	PurposeID  string `query:"purposeId" format:"uuid" maxLength:"36" doc:"Only decisions for this purpose."`
	LatestOnly bool   `query:"latestOnly" default:"true" doc:"Only the decision in force per child, guardian and purpose."`
}

type createDecisionInput struct {
	CreationHeaders
	Body ConsentDecisionCreate
}

type listRequestsInput struct {
	PageParams
	Status    string `query:"status" enum:"received,in_progress,completed,refused" doc:"Only requests in this status."`
	DueBefore string `query:"dueBefore" format:"date-time" maxLength:"35" doc:"Only requests due before this time."`
}

type createRequestInput struct {
	CreationHeaders
	Body DataSubjectRequestCreate
}

type RequestPath struct {
	RequestID value.ID `path:"requestId" format:"uuid" maxLength:"36" doc:"Data subject request ID."`
}

type transitionInput struct {
	RequestPath
	Body DataSubjectRequestTransition
}

type FoundationPath struct {
	FoundationID value.ID `path:"foundationId" format:"uuid" maxLength:"36" doc:"Foundation ID."`
}

type listNoticesInput struct {
	FoundationPath
	PageParams
}

type createNoticeInput struct {
	FoundationPath
	CreationHeaders
	Body PrivacyNoticeCreate
}

type createPurposeInput struct {
	FoundationPath
	CreationHeaders
	Body ConsentPurposeCreate
}

type PurposePath struct {
	PurposeID value.ID `path:"purposeId" format:"uuid" maxLength:"36" doc:"Consent purpose ID."`
}

type listIncidentsInput struct {
	PageParams
	Status string `query:"status" enum:"open,contained,closed" doc:"Only incidents in this status."`
}

type createIncidentInput struct {
	CreationHeaders
	Body IncidentCreate
}

type IncidentPath struct {
	IncidentID value.ID `path:"incidentId" format:"uuid" maxLength:"36" doc:"Incident ID."`
}

type updateIncidentInput struct {
	IncidentPath
	VersionHeaders
	Body IncidentUpdate
}

type createIncidentNoticeInput struct {
	IncidentPath
	CreationHeaders
	Body IncidentNoticeCreate
}

type sendNoticeInput struct {
	NoticeID value.ID `path:"noticeId" format:"uuid" maxLength:"36" doc:"Incident notice ID."`
	Body     IncidentNoticeSend
}

var noticeContent = map[string]*huma.MediaType{
	"application/json": {Schema: &huma.Schema{Ref: "#/components/schemas/PrivacyNotice"}},
	"application/pdf":  {Schema: &huma.Schema{Type: "string", Format: "binary"}},
}

// RegisterContracts describes the privacy operations without enabling them.
func RegisterContracts(c app.Contracts) {
	registerUnit(c)
	registerConsole(c)
}

func registerUnit(c app.Contracts) {
	app.Stub[struct{}, result[PrivacyNotice]](c, "unit", "privacy.notice.read", huma.Operation{
		OperationID: "getCurrentPrivacyNotice", Method: "GET", Path: "/notices/current",
		Summary: "Get current privacy notice", Description: "The notice in effect for the unit's foundation; a PDF with Accept: application/pdf. Problems: no-notice.",
		Errors:    []int{404},
		Responses: map[string]*huma.Response{"200": {Description: "Privacy notice", Content: noticeContent}},
	})
	app.Stub[listPurposesInput, result[ConsentPurposeList]](c, "unit", "privacy.consent.read", huma.Operation{
		OperationID: "listConsentPurposes", Method: "GET", Path: "/consent-purposes",
		Summary: "List consent purposes", Description: "Ordered by code.",
	})
	app.Stub[listDecisionsInput, result[ConsentDecisionList]](c, "unit", "privacy.consent.read", huma.Operation{
		OperationID: "listConsentDecisions", Method: "GET", Path: "/consent-decisions",
		Summary: "List consent decisions", Description: "Newest first, then ID.",
	})
	app.Stub[createDecisionInput, result[ConsentDecision]](c, "unit", "privacy.consent.record", huma.Operation{
		OperationID: "createConsentDecision", Method: "POST", Path: "/consent-decisions",
		Summary: "Record consent decision", DefaultStatus: 201,
		Description: "Problems: purpose-inactive, notice-not-current, evidence-required, guardian-not-found, authority-not-verified.",
		RequestBody: &huma.RequestBody{Description: "The decision and its evidence."},
	})
	app.Stub[listRequestsInput, result[DataSubjectRequestList]](c, "unit", "privacy.request.read", huma.Operation{
		OperationID: "listDataSubjectRequests", Method: "GET", Path: "/data-subject-requests",
		Summary: "List data subject requests", Description: "Earliest due first, then ID.",
	})
	app.Stub[createRequestInput, result[DataSubjectRequest]](c, "unit", "privacy.request.create", huma.Operation{
		OperationID: "createDataSubjectRequest", Method: "POST", Path: "/data-subject-requests",
		Summary: "Record data subject request", Description: "Starts the due time. Problems: subject-not-found.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The request as received."},
	})
	app.Stub[RequestPath, result[DataSubjectRequest]](c, "unit", "privacy.request.read", huma.Operation{
		OperationID: "getDataSubjectRequest", Method: "GET", Path: "/data-subject-requests/{requestId}",
		Summary: "Get data subject request", Description: "One request with its status and due time.",
	})
	app.Stub[RequestPath, result[DataSubjectRequest]](c, "unit", "privacy.request.update", huma.Operation{
		OperationID: "startDataSubjectRequest", Method: "POST", Path: "/data-subject-requests/{requestId}/start",
		Summary: "Start data subject request", Description: "Problems: invalid-transition.", Errors: []int{409},
	})
	app.Stub[transitionInput, result[DataSubjectRequest]](c, "unit", "privacy.request.update", huma.Operation{
		OperationID: "completeDataSubjectRequest", Method: "POST", Path: "/data-subject-requests/{requestId}/complete",
		Summary: "Complete data subject request", Description: "Problems: invalid-transition.", Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The outcome."},
	})
	app.Stub[transitionInput, result[DataSubjectRequest]](c, "unit", "privacy.request.refuse", huma.Operation{
		OperationID: "refuseDataSubjectRequest", Method: "POST", Path: "/data-subject-requests/{requestId}/refuse",
		Summary: "Refuse data subject request", Description: "Problems: invalid-transition.", Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The reason."},
	})
}

func registerConsole(c app.Contracts) {
	app.Stub[listNoticesInput, result[PrivacyNoticeList]](c, "console", "privacy.notice.manage", huma.Operation{
		OperationID: "listPrivacyNotices", Method: "GET", Path: "/console/foundations/{foundationId}/notices",
		Summary: "List privacy notices", Description: "Newest version first.",
	})
	app.Stub[createNoticeInput, result[PrivacyNotice]](c, "console", "privacy.notice.manage", huma.Operation{
		OperationID: "createPrivacyNotice", Method: "POST", Path: "/console/foundations/{foundationId}/notices",
		Summary: "Publish privacy notice", Description: "Problems: effective-date-passed, foundation-not-found.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The new version."},
	})
	app.Stub[createPurposeInput, result[ConsentPurpose]](c, "console", "privacy.purpose.manage", huma.Operation{
		OperationID: "createConsentPurpose", Method: "POST", Path: "/console/foundations/{foundationId}/consent-purposes",
		Summary: "Create consent purpose", Description: "Problems: purpose-code-taken.", DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The new purpose."},
	})
	app.Stub[PurposePath, result[ConsentPurpose]](c, "console", "privacy.purpose.manage", huma.Operation{
		OperationID: "deactivateConsentPurpose", Method: "POST", Path: "/console/consent-purposes/{purposeId}/deactivate",
		Summary: "Deactivate consent purpose", Description: "Problems: already-inactive.", Errors: []int{409},
	})
	app.Stub[listIncidentsInput, result[IncidentList]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "listIncidents", Method: "GET", Path: "/console/incidents",
		Summary: "List incidents", Description: "Newest detection first, then ID.",
	})
	app.Stub[createIncidentInput, result[Incident]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "createIncident", Method: "POST", Path: "/console/incidents",
		Summary: "Record incident", Description: "Creates the required notices. Problems: detected-in-future.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The incident as detected."},
	})
	app.Stub[updateIncidentInput, result[Incident]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "updateIncident", Method: "PATCH", Path: "/console/incidents/{incidentId}",
		Summary: "Update incident", Description: "Problems: invalid-transition.", Errors: []int{409, 412, 428},
		RequestBody: &huma.RequestBody{Description: "The changed fields."},
	})
	app.Stub[createIncidentNoticeInput, result[IncidentNotice]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "createIncidentNotice", Method: "POST", Path: "/console/incidents/{incidentId}/notices",
		Summary: "Add incident notice", Description: "Adds a public notice.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The recipient."},
	})
	app.Stub[sendNoticeInput, result[IncidentNotice]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "markIncidentNoticeSent", Method: "POST", Path: "/console/incident-notices/{noticeId}/send",
		Summary: "Record incident notice sent", Description: "Problems: already-sent.", Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "Dispatch details and evidence."},
	})
}
