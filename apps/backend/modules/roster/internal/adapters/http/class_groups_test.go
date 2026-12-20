package http

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

type scopedGroups struct {
	access.Service
	allowed value.ID
}

func (a scopedGroups) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return access.Filter{ClassGroups: []value.ID{a.allowed}}, nil
}

func (a scopedGroups) Can(_ context.Context, _ string, target access.Target) error {
	if target.ClassGroupID == nil || *target.ClassGroupID != a.allowed {
		return access.ErrNotFound
	}
	return nil
}

type fakeGroups struct {
	state application.GroupState
}

func (f *fakeGroups) Read(context.Context) (application.GroupState, error) { return f.state, nil }

func (f *fakeGroups) WriteGroup(_ context.Context, _ application.GroupChange, apply func(application.GroupState) (domain.ClassGroup, error)) (domain.ClassGroup, error) {
	g, err := apply(f.state)
	if err == nil {
		f.state.Groups = append(f.state.Groups, g)
	}
	return g, err
}

type assignable struct{}

func (assignable) StaffAssignable(context.Context, value.ID, value.Date) error { return nil }

func TestClassGroupHandlers(t *testing.T) {
	ctx := t.Context()
	today, err := value.ParseDate("2027-01-11")
	if err != nil {
		t.Fatal(err)
	}
	year := domain.SchoolYear{ID: value.NewID(), Status: domain.Active, Period: domain.Period{Start: today, End: today.AddDays(90)}}
	grade := domain.GradeLevel{ID: value.NewID()}
	staff := value.NewID()
	store := &fakeGroups{state: application.GroupState{Years: []domain.SchoolYear{year}, Grades: []domain.GradeLevel{grade}}}
	h := Groups{Access: scopedGroups{}, Use: &application.ClassGroups{Store: store, Clock: value.FixedClock{T: today.MidnightUTC()}, Staff: assignable{}}}
	input := created[CreateClassGroupRequest]{Body: CreateClassGroupRequest{SchoolYearID: year.ID, GradeLevelID: grade.ID, Name: "7A", HomeroomStaffID: staff}}
	g, err := h.create(ctx, &input)
	if err != nil || g.Body.HomeroomStaffID == nil || *g.Body.HomeroomStaffID != staff {
		t.Fatalf("create: %v", err)
	}
	input.Body.Name = " 7a "
	_, err = h.create(ctx, &input)
	var problem *app.ProblemDetails
	if !errors.As(err, &problem) || problem.Status != 409 || problem.Type != "https://cendekia.app/problems/class-group-name-taken" {
		t.Fatalf("duplicate: %v", err)
	}
	path := ClassGroupPath{ClassGroupID: g.Body.ID}
	if _, err := h.get(ctx, &path); !errors.As(err, &problem) || problem.Status != 404 {
		t.Fatalf("unrelated group: %v", err)
	}
	if r, err := h.list(ctx, &listClassGroupsInput{}); err != nil || len(r.Body.Items) != 0 {
		t.Fatalf("unrelated list: %v", err)
	}
	h.Access = scopedGroups{allowed: g.Body.ID}
	if r, err := h.list(ctx, &listClassGroupsInput{PageParams: server.PageParams{Limit: 1}}); err != nil || len(r.Body.Items) != 1 {
		t.Fatalf("related list: %v", err)
	}
	if r, err := h.history(ctx, &listHomeroomInput{ClassGroupPath: path}); err != nil || len(r.Body.Items) != 1 {
		t.Fatalf("history: %v", err)
	}
}
