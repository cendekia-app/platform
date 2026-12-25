package http

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

func (f HolidayForm) holiday() domain.Holiday {
	return domain.Holiday{Name: f.Name, Message: f.Message, Dormitories: f.DormitoryIDs, From: f.From, Due: f.DueAt}
}

func (p LeaveCompanyForm) companion() domain.Companion {
	return domain.Companion{Name: p.CompanionName, Relationship: p.CompanionRelationship}
}

func (h Handler) saveHoliday(ctx context.Context, f domain.Holiday) (*app.PrivateBody[HolidaySaved], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	id, err := h.service.SaveHoliday(ctx, f)
	return answer(HolidaySaved{ID: id}, err)
}

func (h Handler) createHoliday(ctx context.Context, in *createHolidayInput) (*app.PrivateBody[HolidaySaved], error) {
	return h.saveHoliday(ctx, in.Body.holiday())
}

func (h Handler) updateHoliday(ctx context.Context, in *updateHolidayInput) (*app.PrivateBody[HolidaySaved], error) {
	f := in.Body.holiday()
	f.ID, f.Version, f.Cancelled = in.ID, in.Version(), in.Body.Cancelled
	return h.saveHoliday(ctx, f)
}

func (h Handler) goHome(ctx context.Context, in *homewardInput) (*app.CreatedBody[LeaveRecord], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	b := in.Body
	l, replay, err := h.service.GoHome(ctx, in.ID, domain.Leave{Student: b.StudentID, Company: b.Company, Companion: b.companion(), Guardian: &b.GuardianID, Via: b.Via, Checked: b.IdentityChecked}, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(leaveBody(l, l.AskedAt), replay), nil
}

func (h Handler) travelTogether(ctx context.Context, in *holidayPupilsInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.TravelTogether(ctx, in.ID, in.Body.StudentIDs))
}

func (h Handler) homeAgain(ctx context.Context, in *holidayPupilsInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.HomeAgain(ctx, in.ID, in.Body.StudentIDs))
}

func (h Handler) setPickup(ctx context.Context, in *pickupInput) (*noContent, error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	return done(h.family.Pickup(ctx, in.ID, in.Body.Company, in.Body.companion()))
}
