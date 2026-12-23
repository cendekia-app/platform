// Package http serves privacy operations behind permission and rollout checks.
package http

import (
	"context"
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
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
	Limit  int32               `query:"limit" minimum:"1" maximum:"200" default:"100" doc:"Maximum records per page."`
	Cursor string              `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
	Active server.OptionalBool `query:"active" doc:"Only active or only inactive purposes; absent means both."`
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

type listFoundationPurposesInput struct {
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
	Source writeSource
	CreationHeaders
	Body IncidentCreate
}

type IncidentPath struct {
	IncidentID value.ID `path:"incidentId" format:"uuid" maxLength:"36" doc:"Incident ID."`
}

type updateIncidentInput struct {
	Source writeSource
	IncidentPath
	VersionHeaders
	Body IncidentUpdate
}

type createIncidentNoticeInput struct {
	Source writeSource
	IncidentPath
	CreationHeaders
	Body IncidentNoticeCreate
}

type sendNoticeInput struct {
	Source   writeSource
	NoticeID value.ID `path:"noticeId" format:"uuid" maxLength:"36" doc:"Incident notice ID."`
	Body     IncidentNoticeSend
}

var noticeContent = map[string]*huma.MediaType{
	"application/json": {Schema: &huma.Schema{Ref: "#/components/schemas/PrivacyNotice"}},
	"application/pdf":  {Schema: &huma.Schema{Type: "string", Format: "binary"}},
}

// RegisterContracts registers privacy operations with their rollout settings.
func (h Handler) RegisterContracts(c app.Contracts) {
	h.registerUnit(c)
	h.registerConsole(c)
}

func (h Handler) registerUnit(c app.Contracts) {
	// The notice answers as JSON or PDF, so its body has no Go type to register the schema from.
	c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[PrivacyNotice](), true, "")
	live[currentInput, currentResult](h.Enabled, c, "unit", "privacy.notice.read", huma.Operation{
		OperationID: "getCurrentPrivacyNotice", Method: "GET", Path: "/notices/current",
		Summary: "Pemberitahuan privasi yang berlaku", Description: "The notice in effect for the unit's foundation; a PDF with Accept: application/pdf. Problems: no-notice.",
		Errors:    []int{404},
		Responses: map[string]*huma.Response{"200": {Description: "Privacy notice", Content: noticeContent}},
	}, h.current)
	live[listPurposesInput, result[ConsentPurposeList]](h.Enabled && h.ConsentEnabled, c, "unit", "privacy.consent.read", huma.Operation{
		OperationID: "listConsentPurposes", Method: "GET", Path: "/consent-purposes",
		Summary: "Daftar tujuan persetujuan", Description: "Ordered by code.",
	}, h.purposes)
	live[listDecisionsInput, result[ConsentDecisionList]](h.Enabled && h.ConsentEnabled, c, "unit", "privacy.consent.read", huma.Operation{
		OperationID: "listConsentDecisions", Method: "GET", Path: "/consent-decisions",
		Summary: "Daftar keputusan persetujuan", Description: "Newest first, then ID.",
	}, h.decisions)
	live[createDecisionInput, result[ConsentDecision]](h.Enabled && h.ConsentEnabled, c, "unit", "privacy.consent.record", huma.Operation{
		OperationID: "createConsentDecision", Method: "POST", Path: "/consent-decisions",
		Summary: "Catat keputusan persetujuan", DefaultStatus: 201,
		Description: "Problems: purpose-inactive, notice-not-current, evidence-required, guardian-not-found, authority-not-verified.",
		RequestBody: &huma.RequestBody{Description: "The decision and its evidence."},
	}, h.decide)
	live[listRequestsInput, result[DataSubjectRequestList]](h.Enabled && h.RequestsEnabled, c, "unit", "privacy.request.read", huma.Operation{
		OperationID: "listDataSubjectRequests", Method: "GET", Path: "/data-subject-requests",
		Summary: "Daftar permintaan subjek data", Description: "Earliest due first, then ID.",
	}, h.requests)
	live[createRequestInput, result[DataSubjectRequest]](h.Enabled && h.RequestsEnabled, c, "unit", "privacy.request.create", huma.Operation{
		OperationID: "createDataSubjectRequest", Method: "POST", Path: "/data-subject-requests",
		Summary: "Catat permintaan subjek data", Description: "Starts the due time. Problems: subject-not-found.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The request as received."},
	}, h.receive)
	live[RequestPath, result[DataSubjectRequest]](h.Enabled && h.RequestsEnabled, c, "unit", "privacy.request.read", huma.Operation{
		OperationID: "getDataSubjectRequest", Method: "GET", Path: "/data-subject-requests/{requestId}",
		Summary: "Detail permintaan subjek data", Description: "One request with its status and due time.",
	}, h.getRequest)
	live[RequestPath, result[DataSubjectRequest]](h.Enabled && h.RequestsEnabled, c, "unit", "privacy.request.update", huma.Operation{
		OperationID: "startDataSubjectRequest", Method: "POST", Path: "/data-subject-requests/{requestId}/start",
		Summary: "Mulai proses permintaan subjek data", Description: "Problems: invalid-transition.", Errors: []int{409},
	}, h.start)
	live[transitionInput, result[DataSubjectRequest]](h.Enabled && h.RequestsEnabled, c, "unit", "privacy.request.update", huma.Operation{
		OperationID: "completeDataSubjectRequest", Method: "POST", Path: "/data-subject-requests/{requestId}/complete",
		Summary: "Selesaikan permintaan subjek data", Description: "Problems: invalid-transition.", Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The outcome."},
	}, h.complete)
	live[transitionInput, result[DataSubjectRequest]](h.Enabled && h.RequestsEnabled, c, "unit", "privacy.request.refuse", huma.Operation{
		OperationID: "refuseDataSubjectRequest", Method: "POST", Path: "/data-subject-requests/{requestId}/refuse",
		Summary: "Tolak permintaan subjek data", Description: "Problems: invalid-transition.", Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The reason."},
	}, h.refuse)
}

func (h Handler) registerConsole(c app.Contracts) {
	i := incidentHandlers{h.Incidents}
	live[listNoticesInput, result[PrivacyNoticeList]](h.Enabled, c, "console", "privacy.notice.manage", huma.Operation{
		OperationID: "listPrivacyNotices", Method: "GET", Path: "/console/foundations/{foundationId}/notices",
		Summary: "Daftar pemberitahuan privasi", Description: "Newest version first.",
	}, h.notices)
	live[createNoticeInput, result[PrivacyNotice]](h.Enabled, c, "console", "privacy.notice.manage", huma.Operation{
		OperationID: "createPrivacyNotice", Method: "POST", Path: "/console/foundations/{foundationId}/notices",
		Summary: "Terbitkan pemberitahuan privasi", Description: "Problems: effective-date-passed, notice-not-printable, foundation-not-found.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The new version."},
	}, h.publish)
	live[listFoundationPurposesInput, result[ConsentPurposeList]](h.Enabled && h.ConsentEnabled, c, "console", "privacy.purpose.manage", huma.Operation{
		OperationID: "listFoundationConsentPurposes", Method: "GET", Path: "/console/foundations/{foundationId}/consent-purposes",
		Summary: "Daftar tujuan persetujuan yayasan", Description: "Active and closed purposes, by code.",
	}, h.foundationPurposes)
	live[createPurposeInput, result[ConsentPurpose]](h.Enabled && h.ConsentEnabled, c, "console", "privacy.purpose.manage", huma.Operation{
		OperationID: "createConsentPurpose", Method: "POST", Path: "/console/foundations/{foundationId}/consent-purposes",
		Summary: "Buat tujuan persetujuan", Description: "Problems: purpose-code-taken.", DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The new purpose."},
	}, h.addPurpose)
	live[PurposePath, result[ConsentPurpose]](h.Enabled && h.ConsentEnabled, c, "console", "privacy.purpose.manage", huma.Operation{
		OperationID: "deactivateConsentPurpose", Method: "POST", Path: "/console/consent-purposes/{purposeId}/deactivate",
		Summary: "Nonaktifkan tujuan persetujuan", Description: "Problems: already-inactive.", Errors: []int{409},
	}, h.deactivate)
	app.Handle[listIncidentsInput, result[IncidentList]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "listIncidents", Method: "GET", Path: "/console/incidents",
		Summary: "Daftar insiden data", Description: "Newest detection first, then ID.",
	}, i.list)
	app.Handle[createIncidentInput, createdIncident](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "createIncident", Method: "POST", Path: "/console/incidents",
		Summary: "Catat insiden data", Description: "Creates the required notices. Problems: detected-in-future, idempotency-key-reused.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The incident as detected."},
	}, i.create)
	app.Handle[updateIncidentInput, result[Incident]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "updateIncident", Method: "PATCH", Path: "/console/incidents/{incidentId}",
		Summary: "Ubah insiden data", Description: "Problems: invalid-transition.", Errors: []int{409, 412, 428},
		RequestBody: &huma.RequestBody{Description: "The changed fields."},
	}, i.update)
	app.Handle[createIncidentNoticeInput, result[IncidentNotice]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "createIncidentNotice", Method: "POST", Path: "/console/incidents/{incidentId}/notices",
		Summary: "Tambah pemberitahuan insiden", Description: "Adds a public notice, due by the foundation's own deadline. Problems: invalid-transition.", DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The recipient."},
	}, i.addPublic)
	app.Handle[sendNoticeInput, result[IncidentNotice]](c, "console", "privacy.incident.manage", huma.Operation{
		OperationID: "markIncidentNoticeSent", Method: "POST", Path: "/console/incident-notices/{noticeId}/send",
		Summary: "Catat pemberitahuan insiden terkirim", Description: "Problems: already-sent.", Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "Dispatch details and evidence."},
	}, i.send)
}

func live[I, O any](enabled bool, c app.Contracts, scope, permission string, op huma.Operation, fn func(context.Context, *I) (*O, error)) {
	if !enabled {
		app.Stub[I, O](c, scope, permission, op)
		return
	}
	app.Handle(c, scope, permission, op, func(ctx context.Context, in *I) (*O, error) {
		if scope == "console" {
			ctx = tenancy.WithConsole(ctx)
		}
		return fn(ctx, in)
	})
}
