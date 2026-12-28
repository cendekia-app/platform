package http

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

func (p LeavePlan) leave() domain.Leave {
	return domain.Leave{Kind: p.Kind, Reason: p.Reason, Begins: p.Begins, Due: p.DueAt, Company: p.Company,
		Companion: domain.Companion{Name: p.CompanionName, Relationship: p.CompanionRelationship}}
}

func leaveBody(l domain.Leave, now time.Time) LeaveRecord {
	return LeaveRecord{ID: l.ID, Kind: l.Kind, HolidayID: l.Holiday, LeaveTerms: LeaveTerms{Reason: l.Reason, Begins: l.Begins, DueAt: l.Due, Company: l.Company, CompanionName: l.Companion.Name, CompanionRelationship: l.Companion.Relationship},
		State: l.Standing(now), Late: l.Late(now), Note: l.Note, AskedAt: l.AskedAt, WentAt: l.WentAt, ReturnedAt: l.BackAt}
}

func (h Handler) leaves(ctx context.Context, _ *struct{}) (*app.PrivateBody[ResidentLeaves], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Leaves(ctx)
	out := ResidentLeaves{Items: make([]ResidentLeave, len(found.Items)), Holidays: make([]Holiday, len(found.Holidays)), Today: found.Today}
	for i, f := range found.Holidays {
		out.Holidays[i] = Holiday{ID: f.ID, Version: f.Version, HolidayForm: HolidayForm{Name: f.Name, Message: f.Message, DormitoryIDs: f.Dormitories, From: f.From, DueAt: f.Due}}
	}
	for i, l := range found.Items {
		out.Items[i] = ResidentLeave{LeaveRecord: leaveBody(l.Leave, found.At), StudentID: l.Student, StudentName: l.Pupil.Name, GuardianID: l.Guardian}
		if l.Via != "" {
			out.Items[i].Via = &found.Items[i].Via
		}
	}
	return answer(out, err)
}

func (h Handler) leaveOptions(ctx context.Context, in *StudentPath) (*app.PrivateBody[LeaveOptions], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.Agreeing(ctx, in.ID)
	out := LeaveOptions{Guardians: make([]LeaveGuardian, len(rows))}
	for i, g := range rows {
		out.Guardians[i] = LeaveGuardian(g)
	}
	return answer(out, err)
}

func (h Handler) createLeave(ctx context.Context, in *leaveInput) (*app.CreatedBody[LeaveRecord], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	l := in.Body.leave()
	l.Student, l.Guardian = in.Body.StudentID, in.Body.GuardianID
	if in.Body.Via != nil {
		l.Via = *in.Body.Via
	}
	l, replay, err := h.service.Ask(ctx, l, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(leaveBody(l, l.AskedAt), replay), nil
}

func (h Handler) decide(ctx context.Context, in *decisionInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.Decide(ctx, in.ID, in.Body.Approved, in.Body.Note))
}

func (h Handler) depart(ctx context.Context, in *departureInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.Go(ctx, in.ID, in.Body.IdentityChecked))
}

func (h Handler) back(ctx context.Context, in *LeavePath) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.Back(ctx, in.ID))
}

func (h Handler) cancel(ctx context.Context, in *LeavePath) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.Cancel(ctx, in.ID))
}

func (h Handler) childLeaves(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildLeaves], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	found, err := h.family.Leaves(ctx)
	out := ChildLeaves{Items: make([]ChildLeave, len(found.Items)), Today: found.Me.Today}
	for i, l := range found.Items {
		out.Items[i] = childLeave(l, found.Me)
	}
	return answer(out, err)
}

// childLeave says whose word a leave is without naming the other guardian.
func childLeave(l domain.Leave, me application.Parent) ChildLeave {
	by := "guardian"
	switch {
	case l.Via != domain.ViaPortal:
		by = "school"
	case l.Guardian != nil && *l.Guardian == me.Guardian:
		by = "you"
	}
	return ChildLeave{LeaveRecord: leaveBody(l, me.At), AskedBy: by}
}

func (h Handler) askChildLeave(ctx context.Context, in *childLeaveInput) (*app.CreatedBody[ChildLeave], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	me, l, replay, err := h.family.Ask(ctx, in.Body.leave(), in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(childLeave(l, me), replay), nil
}

func (h Handler) cancelChildLeave(ctx context.Context, in *LeavePath) (*noContent, error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	return done(h.family.Cancel(ctx, in.ID))
}
