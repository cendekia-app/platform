package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type ticketQuery struct {
	PageParams
	FoundationID value.ID `query:"foundationId" format:"uuid" maxLength:"36" doc:"Filter by foundation."`
	Status       string   `query:"status" enum:"open,responded,resolved" doc:"Filter by ticket status."`
	ReceivedFrom string   `query:"receivedFrom" format:"date" maxLength:"10" doc:"First contact day inclusive, in Asia/Jakarta."`
	ReceivedTo   string   `query:"receivedTo" format:"date" maxLength:"10" doc:"Last contact day inclusive, in Asia/Jakarta."`
}
type TicketPath struct {
	ID value.ID `path:"ticketId" format:"uuid" maxLength:"36" doc:"Support ticket ID."`
}
type changeTicket struct {
	TicketPath
	VersionHeaders
}
type createTicket struct {
	CreationHeaders
	Body domain.CreateSupportTicketRequest
}
type createdTicket struct {
	IdempotentReplayed string `header:"Idempotent-Replayed" enum:"true" doc:"True when returning the original ticket."`
	Body               domain.SupportTicket
}
type editTicket struct {
	TicketPath
	VersionHeaders
	Body domain.UpdateSupportTicketRequest
}
type respondTicket struct {
	TicketPath
	VersionHeaders
	Body domain.RespondSupportTicketRequest
}
type resolveTicket struct {
	TicketPath
	VersionHeaders
	Body domain.ResolveSupportTicketRequest
}

func (h *Console) registerSupport(c app.Contracts) {
	const base = "/console/support-tickets"
	const item = base + "/{ticketId}"
	const read = "billing.support_ticket.read"
	const update = "billing.support_ticket.update"
	app.Stub[ticketQuery, result[domain.SupportTicketPage]](c, "console", read, huma.Operation{OperationID: "listSupportTickets", Method: "GET", Path: base, Summary: "List support tickets", Description: "Filter by foundation, status and inclusive contact dates. Newest contact first, then descending ID."})
	app.Stub[TicketPath, result[domain.SupportTicket]](c, "console", read, huma.Operation{OperationID: "getSupportTicket", Method: "GET", Path: item, Summary: "Read a support ticket", Description: "Read one console ticket with its current version and response times."})
	app.Stub[createTicket, createdTicket](c, "console", "billing.support_ticket.create", huma.Operation{OperationID: "createSupportTicket", Method: "POST", Path: base, DefaultStatus: 201, Summary: "Record a support contact", Description: "Record the reporter role only. Problems: personal-data-in-summary, unit-not-in-foundation, idempotency-key-reused.", RequestBody: &huma.RequestBody{Description: "Contact details without personal data."}})
	app.Stub[editTicket, result[domain.SupportTicket]](c, "console", update, huma.Operation{OperationID: "updateSupportTicket", Method: "PATCH", Path: item, Summary: "Correct an active support ticket", Description: "Change at least one field. Problems: personal-data-in-summary, unit-not-in-foundation, ticket-resolved.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "Changed ticket fields."}})
	app.Stub[respondTicket, result[domain.SupportTicket]](c, "console", update, huma.Operation{OperationID: "respondSupportTicket", Method: "POST", Path: item + "/respond", Summary: "Record a first response", Description: "Measure working minutes since contact. Problems: already-responded, ticket-resolved.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "Time of first response."}})
	app.Stub[resolveTicket, result[domain.SupportTicket]](c, "console", update, huma.Operation{OperationID: "resolveSupportTicket", Method: "POST", Path: item + "/resolve", Summary: "Resolve a support ticket", Description: "Resolution counts as a response if none was recorded. Problems: personal-data-in-summary, ticket-resolved.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "Resolution without personal data."}})
	app.Stub[changeTicket, result[domain.SupportTicket]](c, "console", update, huma.Operation{OperationID: "reopenSupportTicket", Method: "POST", Path: item + "/reopen", Summary: "Reopen a resolved ticket", Description: "Begin a new response cycle while retaining history. Problem: ticket-open.", Errors: []int{409, 412, 428}})
}
