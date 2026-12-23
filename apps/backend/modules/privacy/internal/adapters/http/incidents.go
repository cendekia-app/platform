package http

import (
	"context"
	"errors"
	"net/netip"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/domain"
)

// IncidentStore keeps breaches for console staff.
type IncidentStore interface {
	List(ctx context.Context, status string, cursor *value.ID, limit int32) ([]domain.Incident, error)
	Create(ctx context.Context, actor value.ID, key string, in domain.Incident) (domain.Incident, bool, error)
	Change(ctx context.Context, id value.ID, version int32, c domain.Change) (domain.Incident, error)
	AddPublic(ctx context.Context, id value.ID) (domain.Notice, error)
	Send(ctx context.Context, actor, notice value.ID, d domain.Dispatch) (domain.Notice, error)
}

type incidentHandlers struct{ store IncidentStore }

// writeSource keeps where a console request came from, for the audit trail.
type writeSource struct {
	ip    netip.Addr
	agent string
}

func (s *writeSource) Resolve(c huma.Context) []error {
	s.agent, s.ip = c.Header("User-Agent"), server.ClientIP(c.Context())
	return nil
}

type createdIncident struct {
	Replayed string `header:"Idempotent-Replayed" enum:"true" doc:"True when this key already recorded the incident."`
	Body     Incident
}

func problem(status int, kind, title string, fields ...app.ProblemDetail) error {
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + kind, Status: status, Title: title, Errors: fields}
}

func incidentProblem(err error) error {
	var field domain.FieldError
	var stale domain.StaleError
	var step domain.StepError
	switch {
	case errors.As(err, &field):
		return problem(422, "validation-failed", field.Message, app.ProblemDetail{Location: "body." + field.Field, Message: field.Message})
	case errors.As(err, &stale):
		return &app.VersionConflict{ProblemDetails: app.ProblemDetails{Type: "https://cendekia.app/problems/version-conflict", Status: 412, Title: "Data sudah berubah, muat ulang halaman"}, CurrentVersion: stale.Current}
	case errors.As(err, &step):
		return problem(409, "invalid-transition", step.Reason)
	case errors.Is(err, domain.ErrDetection):
		const title = "Waktu ditemukan tidak boleh setelah sekarang"
		return problem(422, "detected-in-future", title, app.ProblemDetail{Location: "body.detectedAt", Message: title})
	case errors.Is(err, domain.ErrAlreadySent):
		return problem(409, "already-sent", "Pemberitahuan ini sudah dicatat terkirim")
	case errors.Is(err, domain.ErrMissing):
		return problem(404, "not-found", "Data tidak ditemukan")
	case errors.Is(err, domain.ErrKeyReused):
		return problem(422, "idempotency-key-reused", "Kunci sudah dipakai untuk data lain")
	case errors.Is(err, domain.ErrCursor):
		const title = "Penanda halaman tidak valid"
		return problem(422, "validation-failed", title, app.ProblemDetail{Location: "query.cursor", Message: title})
	}
	return err
}

// caller returns the console context and account. The authorizer has already checked the console permission; this
// refuses a caller whose identity cannot be written to the audit trail.
func (h incidentHandlers) caller(ctx context.Context, s writeSource) (context.Context, value.ID, error) {
	if h.store == nil {
		return nil, value.ID{}, problem(501, "not-implemented", "Fitur ini belum tersedia")
	}
	subject, _ := tenancy.SubjectFrom(ctx)
	id, err := value.ParseID(subject)
	if err != nil || !tenancy.IsConsoleIdentity(ctx) {
		return nil, value.ID{}, problem(403, "forbidden", "Anda tidak punya akses")
	}
	actor := tenancy.Actor{Kind: tenancy.ActorUser, Subject: subject, Role: "console_staff", IP: s.ip, UserAgent: s.agent}
	return tenancy.WithConsole(tenancy.WithActor(ctx, actor)), id, nil
}

func wireNotice(n domain.Notice) IncidentNotice {
	out := IncidentNotice{ID: n.ID, Recipient: n.Recipient, DueAt: n.DueAt, Status: n.Status, SentAt: n.SentAt, EvidenceRef: n.Evidence}
	if n.Channel != nil {
		out.Channel = *n.Channel
	}
	return out
}

func wireIncident(i domain.Incident) Incident {
	out := Incident{
		ID: i.ID, FoundationID: i.FoundationID, UnitIDs: i.UnitIDs, DetectedAt: i.DetectedAt, Severity: i.Severity,
		Summary: i.Summary, ProcessorAwareAt: i.ProcessorAwareAt, ControllerAwareAt: i.ControllerAwareAt,
		PublicNoticeRequired: i.PublicNotice, AffectedSubjectCount: i.Affected, Status: i.Status, Version: i.Version,
		Notices: make([]IncidentNotice, len(i.Notices)),
	}
	for at, n := range i.Notices {
		out.Notices[at] = wireNotice(n)
	}
	return out
}

func (h incidentHandlers) list(ctx context.Context, in *listIncidentsInput) (*result[IncidentList], error) {
	ctx, _, err := h.caller(ctx, writeSource{})
	if err != nil {
		return nil, err
	}
	var cursor *value.ID
	if in.Cursor != "" {
		id, err := value.ParseID(in.Cursor)
		if err != nil {
			return nil, incidentProblem(domain.ErrCursor)
		}
		cursor = &id
	}
	rows, err := h.store.List(ctx, in.Status, cursor, in.Limit)
	if err != nil {
		return nil, incidentProblem(err)
	}
	page := IncidentList{Items: []Incident{}}
	if len(rows) > int(in.Limit) {
		rows = rows[:in.Limit]
		page.NextCursor = new(rows[in.Limit-1].ID.String())
	}
	for _, r := range rows {
		page.Items = append(page.Items, wireIncident(r))
	}
	return &result[IncidentList]{Body: page}, nil
}

func (h incidentHandlers) create(ctx context.Context, in *createIncidentInput) (*createdIncident, error) {
	ctx, actor, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	b := in.Body
	i, replayed, err := h.store.Create(ctx, actor, in.Key, domain.Incident{
		FoundationID: b.FoundationID, UnitIDs: b.UnitIDs, DetectedAt: b.DetectedAt.UTC(), Severity: b.Severity, Summary: b.Summary,
		ProcessorAwareAt: b.ProcessorAwareAt.Value, ControllerAwareAt: b.ControllerAwareAt.Value,
		PublicNotice: b.PublicNoticeRequired.Value != nil && *b.PublicNoticeRequired.Value, Affected: b.AffectedSubjectCount.Value,
	})
	if err != nil {
		return nil, incidentProblem(err)
	}
	out := &createdIncident{Body: wireIncident(i)}
	if replayed {
		out.Replayed = "true"
	}
	return out, nil
}

func (h incidentHandlers) update(ctx context.Context, in *updateIncidentInput) (*result[Incident], error) {
	ctx, _, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	version, err := strconv.ParseInt(strings.Trim(in.IfMatch, `"`), 10, 32)
	if err != nil {
		return nil, problem(422, "validation-failed", "Versi data tidak valid")
	}
	b := in.Body
	i, err := h.store.Change(ctx, in.IncidentID, int32(version), domain.Change{
		Severity: b.Severity.Value, Summary: b.Summary.Value, Status: b.Status.Value, ProcessorAwareAt: b.ProcessorAwareAt.Value,
		ControllerAwareAt: b.ControllerAwareAt.Value, PublicNotice: b.PublicNoticeRequired.Value, Affected: b.AffectedSubjectCount.Value,
	})
	if err != nil {
		return nil, incidentProblem(err)
	}
	return &result[Incident]{Body: wireIncident(i)}, nil
}

func (h incidentHandlers) addPublic(ctx context.Context, in *createIncidentNoticeInput) (*result[IncidentNotice], error) {
	ctx, _, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	n, err := h.store.AddPublic(ctx, in.IncidentID)
	if err != nil {
		return nil, incidentProblem(err)
	}
	return &result[IncidentNotice]{Body: wireNotice(n)}, nil
}

func (h incidentHandlers) send(ctx context.Context, in *sendNoticeInput) (*result[IncidentNotice], error) {
	ctx, actor, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	b := in.Body
	n, err := h.store.Send(ctx, actor, in.NoticeID, domain.Dispatch{
		Channel: b.Channel, SentAt: b.SentAt, Exposure: b.ExposureCategories, How: b.ExposureTimingAndMethod,
		Mitigation: b.MitigationAndRecovery, Evidence: b.EvidenceRef, Complete: b.Complete,
	})
	if err != nil {
		return nil, incidentProblem(err)
	}
	return &result[IncidentNotice]{Body: wireNotice(n)}, nil
}
