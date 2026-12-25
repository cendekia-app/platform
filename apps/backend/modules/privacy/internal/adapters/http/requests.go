package http

import (
	"context"

	a "github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

func (h Handler) requests(ctx context.Context, in *listRequestsInput) (*result[DataSubjectRequestList], error) {
	q, err := search(in.Limit, in.Cursor)
	if err != nil {
		return nil, err
	}
	q.Status, q.Due = in.Status, in.DueBefore
	rs, err := h.Requests.ReadRequests(ctx, q, nil)
	if err != nil {
		return nil, problem(err)
	}
	items, next := page(rs, q, func(r a.Request) DataSubjectRequest { return DataSubjectRequest(r) })
	return &result[DataSubjectRequestList]{DataSubjectRequestList{items, next}}, nil
}
func request(r a.Request, err error) (*result[DataSubjectRequest], error) {
	if err != nil {
		return nil, problem(err)
	}
	return &result[DataSubjectRequest]{DataSubjectRequest(r)}, nil
}
func (h Handler) getRequest(ctx context.Context, in *RequestPath) (*result[DataSubjectRequest], error) {
	rs, err := h.Requests.ReadRequests(ctx, a.Search{Limit: 1}, &in.RequestID)
	if err != nil {
		return nil, problem(err)
	}
	if len(rs) == 0 {
		return nil, problem(a.NotFound)
	}
	return request(rs[0], nil)
}
func (h Handler) receive(ctx context.Context, in *createRequestInput) (*result[DataSubjectRequest], error) {
	b := in.Body
	r := a.Request{SubjectType: b.SubjectType, SubjectID: b.SubjectID, RequesterRelation: b.RequesterRelation, Type: b.Type, IdentityCheck: b.IdentityCheck, ReceivedAt: b.ReceivedAt}
	if b.Description.Value != nil {
		r.Description = *b.Description.Value
	}
	return request(h.Requests.Receive(ctx, in.Key, r))
}
func (h Handler) start(ctx context.Context, in *RequestPath) (*result[DataSubjectRequest], error) {
	return request(h.Requests.Move(ctx, in.RequestID, "in_progress", ""))
}
func (h Handler) complete(ctx context.Context, in *transitionInput) (*result[DataSubjectRequest], error) {
	return request(h.Requests.Move(ctx, in.RequestID, "completed", in.Body.Note))
}
func (h Handler) refuse(ctx context.Context, in *transitionInput) (*result[DataSubjectRequest], error) {
	return request(h.Requests.Move(ctx, in.RequestID, "refused", in.Body.Note))
}
