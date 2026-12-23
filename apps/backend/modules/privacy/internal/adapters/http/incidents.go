package http

import (
	"context"
	"strconv"
	"strings"

	a "github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

func incident(r a.Incident) Incident {
	out := Incident{ID: r.ID, FoundationID: r.FoundationID, UnitIDs: r.UnitIDs, DetectedAt: r.DetectedAt, Severity: r.Severity, Summary: r.Summary, ProcessorAwareAt: r.ProcessorAwareAt, ControllerAwareAt: r.ControllerAwareAt, PublicNoticeRequired: r.PublicNoticeRequired, AffectedSubjectCount: r.AffectedSubjectCount, Status: r.Status, Version: r.Version, Notices: make([]IncidentNotice, len(r.Notices))}
	for i, n := range r.Notices {
		out.Notices[i] = IncidentNotice(n)
	}
	return out
}
func (h Handler) incidents(ctx context.Context, in *listIncidentsInput) (*result[IncidentList], error) {
	q, err := search(in.Limit, in.Cursor)
	if err != nil {
		return nil, err
	}
	q.Status = in.Status
	list, err := h.Cases.Incidents(ctx, q)
	if err != nil {
		return nil, problem(err)
	}
	items, next := page(list, q, incident)
	return &result[IncidentList]{IncidentList{items, next}}, nil
}
func (h Handler) open(ctx context.Context, in *createIncidentInput) (*result[Incident], error) {
	b := in.Body
	r := a.Incident{FoundationID: b.FoundationID, UnitIDs: b.UnitIDs, DetectedAt: b.DetectedAt, Severity: b.Severity, Summary: b.Summary, ProcessorAwareAt: b.ProcessorAwareAt.Value, ControllerAwareAt: b.ControllerAwareAt.Value, AffectedSubjectCount: b.AffectedSubjectCount.Value}
	if b.PublicNoticeRequired.Value != nil {
		r.PublicNoticeRequired = *b.PublicNoticeRequired.Value
	}
	out, err := h.Cases.Open(ctx, in.Key, r)
	if err != nil {
		return nil, problem(err)
	}
	return &result[Incident]{incident(out)}, nil
}
func (h Handler) update(ctx context.Context, in *updateIncidentInput) (*result[Incident], error) {
	b := in.Body
	version, err := strconv.ParseInt(strings.Trim(in.IfMatch, "\""), 10, 32)
	if err != nil {
		return nil, problem(a.Version)
	}
	out, err := h.Cases.Update(ctx, in.IncidentID, int32(version), a.Edit{Severity: b.Severity.Value, Summary: b.Summary.Value, Processor: b.ProcessorAwareAt.Value, Controller: b.ControllerAwareAt.Value, Public: b.PublicNoticeRequired.Value, Count: b.AffectedSubjectCount.Value, Status: b.Status.Value})
	if err != nil {
		return nil, problem(err)
	}
	return &result[Incident]{incident(out)}, nil
}
func (h Handler) public(ctx context.Context, in *createIncidentNoticeInput) (*result[IncidentNotice], error) {
	n, err := h.Cases.PublicNotice(ctx, in.IncidentID)
	if err != nil {
		return nil, problem(err)
	}
	return &result[IncidentNotice]{IncidentNotice(n)}, nil
}
func (h Handler) send(ctx context.Context, in *sendNoticeInput) (*result[IncidentNotice], error) {
	n, err := h.Cases.Send(ctx, in.NoticeID, a.Attempt(in.Body))
	if err != nil {
		return nil, problem(err)
	}
	return &result[IncidentNotice]{IncidentNotice(n)}, nil
}
