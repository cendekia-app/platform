package http

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

func (h Handler) childPickup(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildPickup], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	p, err := h.family.Pickup(ctx)
	out := ChildPickup{Today: p.Me.Today, Records: make([]ChildGateRecord, len(p.Records)), Permits: make([]ChildCollector, len(p.Permits))}
	for i, r := range p.Records {
		out.Records[i] = ChildGateRecord{Day: r.Day, Kind: r.Kind, RecordedAt: r.At, CollectorName: r.Collector.Name, Relationship: r.Collector.Relationship}
	}
	for i, x := range p.Permits {
		out.Permits[i] = childCollector(x, p.Me)
	}
	return answer(out, err)
}

// childCollector says whose word a permit is without naming the other guardian (FR-009).
func childCollector(p domain.Permit, me application.Parent) ChildCollector {
	by := "guardian"
	switch {
	case p.Via != domain.ViaPortal:
		by = "school"
	case p.Guardian == me.Guardian:
		by = "you"
	}
	return ChildCollector{ID: p.ID, PermitDays: permitDays(p), GivenBy: by}
}

func (h Handler) giveChildPermit(ctx context.Context, in *childPermitInput) (*app.CreatedBody[ChildCollector], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	me, p, replay, err := h.family.GivePermit(ctx, permitOf(in.Body), in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(childCollector(p, me), replay), nil
}

func (h Handler) withdrawChildPermit(ctx context.Context, in *PermitPath) (*noContent, error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	return done(h.family.WithdrawPermit(ctx, in.ID))
}

func (h Handler) childDiary(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildDiary], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	rows, err := h.family.Diary(ctx)
	out := ChildDiary{Items: make([]ChildDiaryDay, len(rows))}
	for i, r := range rows {
		out.Items[i] = ChildDiaryDay(r)
	}
	return answer(out, err)
}
