package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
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
	Body UpdateSupportTicketRequest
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
	app.Handle[ticketQuery, result[domain.SupportTicketPage]](c, "console", read, huma.Operation{OperationID: "listSupportTickets", Method: "GET", Path: base, Summary: "List support tickets", Description: "Filter by foundation, status and inclusive contact dates. Newest contact first, then descending ID."}, h.listSupportTickets)
	app.Handle[TicketPath, result[domain.SupportTicket]](c, "console", read, huma.Operation{OperationID: "getSupportTicket", Method: "GET", Path: item, Summary: "Read a support ticket", Description: "Read one console ticket with its current version and response times."}, h.getSupportTicket)
	app.Handle[createTicket, createdTicket](c, "console", "billing.support_ticket.create", huma.Operation{OperationID: "createSupportTicket", Method: "POST", Path: base, DefaultStatus: 201, Summary: "Record a support contact", Description: "Record the reporter role only. Problems: personal-data-in-summary, unit-not-in-foundation, idempotency-key-reused.", RequestBody: &huma.RequestBody{Description: "Contact details without personal data."}}, h.createSupportTicket)
	app.Handle[editTicket, result[domain.SupportTicket]](c, "console", update, huma.Operation{OperationID: "updateSupportTicket", Method: "PATCH", Path: item, Summary: "Correct an active support ticket", Description: "Change at least one field. Problems: personal-data-in-summary, unit-not-in-foundation, ticket-resolved.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "Changed ticket fields."}}, h.updateSupportTicket)
	app.Handle[respondTicket, result[domain.SupportTicket]](c, "console", update, huma.Operation{OperationID: "respondSupportTicket", Method: "POST", Path: item + "/respond", Summary: "Record a first response", Description: "Measure working minutes since contact. Problems: already-responded, ticket-resolved, answer-in-the-app.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "Time of first response."}}, h.respondSupportTicket)
	app.Handle[resolveTicket, result[domain.SupportTicket]](c, "console", update, huma.Operation{OperationID: "resolveSupportTicket", Method: "POST", Path: item + "/resolve", Summary: "Resolve a support ticket", Description: "Resolution counts as a response if none was recorded, and is the last message of a question from the app. Problems: personal-data-in-summary, ticket-resolved.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "Resolution without personal data."}}, h.resolveSupportTicket)
	app.Handle[changeTicket, result[domain.SupportTicket]](c, "console", update, huma.Operation{OperationID: "reopenSupportTicket", Method: "POST", Path: item + "/reopen", Summary: "Reopen a resolved ticket", Description: "Begin a new response cycle while retaining history. Problem: ticket-open.", Errors: []int{409, 412, 428}}, h.reopenSupportTicket)
}

func (h *Console) ticketActor(ctx context.Context) (value.ID, error) {
	if h.Tickets == nil {
		return value.ID{}, namedProblem(501, "not-implemented", "Fitur ini belum tersedia", nil)
	}
	sub, _ := tenancy.SubjectFrom(ctx)
	id, err := value.ParseID(sub)
	if err != nil || !tenancy.IsConsoleIdentity(ctx) {
		return value.ID{}, namedProblem(403, "forbidden", "Anda tidak punya akses", nil)
	}
	return id, nil
}

func (h *Console) listSupportTickets(ctx context.Context, in *ticketQuery) (*result[domain.SupportTicketPage], error) {
	if _, err := h.ticketActor(ctx); err != nil {
		return nil, err
	}
	from, until, err := application.TicketDates(in.ReceivedFrom, in.ReceivedTo)
	if err != nil {
		return nil, ticketProblem(ctx, err)
	}
	page, err := h.Tickets.List(consoleContext(ctx), application.TicketFilter{Foundation: in.FoundationID, Status: in.Status, Cursor: in.Cursor, Limit: int(in.Limit), From: from, Until: until})
	if err != nil {
		return nil, ticketProblem(ctx, err)
	}
	return &result[domain.SupportTicketPage]{Body: page}, nil
}

type ticketResult = result[domain.SupportTicket]

func (h *Console) getSupportTicket(ctx context.Context, in *TicketPath) (*ticketResult, error) {
	if _, err := h.ticketActor(ctx); err != nil {
		return nil, err
	}
	r, err := h.Tickets.Get(consoleContext(ctx), in.ID)
	if err != nil {
		return nil, ticketProblem(ctx, err)
	}
	return &ticketResult{Body: r}, nil
}

func (h *Console) createSupportTicket(ctx context.Context, in *createTicket) (*createdTicket, error) {
	actor, err := h.ticketActor(ctx)
	if err != nil {
		return nil, err
	}
	r, replay, err := h.Tickets.Create(consoleContext(ctx), actor, in.Key, in.Body)
	if err != nil {
		return nil, ticketWriteProblem(ctx, err, "body.receivedAt", "body.summary")
	}
	out := &createdTicket{Body: r}
	if replay {
		out.IdempotentReplayed = "true"
	}
	return out, nil
}

func (h *Console) updateSupportTicket(ctx context.Context, in *editTicket) (*ticketResult, error) {
	return h.change(ctx, in.ID, in.IfMatch, domain.TicketChange{Action: "update", Patch: domain.UpdateSupportTicketRequest(in.Body)})
}
func (h *Console) respondSupportTicket(ctx context.Context, in *respondTicket) (*ticketResult, error) {
	return h.change(ctx, in.ID, in.IfMatch, domain.TicketChange{Action: "respond", At: in.Body.RespondedAt})
}
func (h *Console) resolveSupportTicket(ctx context.Context, in *resolveTicket) (*ticketResult, error) {
	return h.change(ctx, in.ID, in.IfMatch, domain.TicketChange{Action: "resolve", Resolution: in.Body.Resolution})
}
func (h *Console) reopenSupportTicket(ctx context.Context, in *changeTicket) (*ticketResult, error) {
	return h.change(ctx, in.ID, in.IfMatch, domain.TicketChange{Action: "reopen"})
}

func (h *Console) change(ctx context.Context, id value.ID, match string, c domain.TicketChange) (*ticketResult, error) {
	actor, err := h.ticketActor(ctx)
	if err != nil {
		return nil, err
	}
	version, err := parseIfMatch(match)
	if err != nil {
		return nil, ticketProblem(ctx, domain.ErrTicketInvalid)
	}
	r, err := h.Tickets.Change(consoleContext(ctx), actor, id, version, c)
	if err != nil {
		field := "body.summary"
		if c.Action == "resolve" {
			field = "body.resolution"
		}
		return nil, ticketWriteProblem(ctx, err, "body.respondedAt", field)
	}
	return &ticketResult{Body: r}, nil
}

func ticketWriteProblem(ctx context.Context, err error, field, textField string) error {
	if errors.Is(err, domain.ErrPersonalData) {
		const title = "Jangan sertakan data pribadi"
		return &app.ProblemDetails{Status: 422, Type: problemPrefix + "personal-data-in-summary", Title: title, Errors: []app.ProblemDetail{{Location: textField, Message: title}}}
	}
	if !errors.Is(err, domain.ErrTicketTime) {
		return ticketProblem(ctx, err)
	}
	const title = "Periksa waktu laporan dan tanggapan"
	return &app.ProblemDetails{Status: 422, Type: problemPrefix + "validation-failed", Title: title, Errors: []app.ProblemDetail{{Location: field, Message: title}}}
}

func ticketProblem(ctx context.Context, err error) error {
	var conflict domain.VersionConflictError
	if errors.As(err, &conflict) {
		return mapPlanError(err)
	}
	for _, p := range []struct {
		err         error
		status      int
		code, title string
	}{
		{domain.ErrTicketMissing, 404, "not-found", "Tiket tidak ditemukan"},
		{domain.ErrTicketUnit, 422, "unit-not-in-foundation", "Satuan pendidikan bukan bagian dari yayasan ini"},
		{domain.ErrTicketResolved, 409, "ticket-resolved", "Tiket sudah selesai"},
		{domain.ErrTicketOpen, 409, "ticket-open", "Tiket masih terbuka"},
		{domain.ErrNotFromApp, 409, "not-from-the-app", "Tiket ini tidak dikirim dari aplikasi"},
		{domain.ErrAnswerInApp, 409, "answer-in-the-app", "Jawab pertanyaan ini lewat percakapan"},
		{domain.ErrAlreadyResponded, 409, "already-responded", "Tanggapan pertama sudah dicatat"},
		{domain.ErrTicketKey, 422, "idempotency-key-reused", "Kunci permintaan sudah digunakan"},
		{domain.ErrTicketInvalid, 422, "validation-failed", "Periksa data tiket"},
		{domain.ErrInvalidCursor, 422, "invalid-cursor", "Muat ulang daftar tiket"},
	} {
		if errors.Is(err, p.err) {
			return namedProblem(p.status, p.code, p.title, nil)
		}
	}
	obs.ContextLogger(ctx, slog.Default()).ErrorContext(ctx, "ticket operation failed", "error_type", fmt.Sprintf("%T", err))
	return namedProblem(503, "service-unavailable", "Tiket belum dapat diproses. Coba lagi nanti.", nil)
}

type UpdateSupportTicketRequest domain.UpdateSupportTicketRequest

func (*UpdateSupportTicketRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.MinProperties = new(1)
	return s
}

func (UpdateSupportTicketRequest) SchemaDescription() string {
	return "Change at least one field on an unresolved support ticket."
}
