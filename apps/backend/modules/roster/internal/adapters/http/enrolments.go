package http

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

const enrolmentRead = "roster.enrolment.read"

func (h *Groups) checkCore(ctx context.Context, write bool) error {
	if h.Access == nil || h.Core == nil || h.Enrolments.People == nil {
		return application.ErrUnavailable
	}
	return h.Core.Check(ctx, "core", write)
}

func enrolmentView(r application.EnrolmentRow) Enrolment {
	out := Enrolment{ID: r.ID, StudentID: r.Student, SemesterID: r.Semester, ClassGroupID: r.Group, EffectiveFrom: r.From, Status: "active", StudentName: r.Info.FullName, StudentStatus: StudentStatus(r.Info.Status), Version: r.Version}
	if r.Info.NIS != "" {
		out.StudentNIS = &r.Info.NIS
	}
	if r.Info.NISN != "" {
		out.StudentNISN = &r.Info.NISN
	}
	if r.Ended != nil {
		out.Status = "ended"
		out.EndedOn = new(r.Ended.String())
		out.EndReason = new(EnrolmentEndReason(r.Reason))
	}
	return out
}

func (h *Groups) writeEnrolment(ctx context.Context, action string, c application.EnrolmentChange) (*result[Enrolment], error) {
	if err := h.checkCore(ctx, true); err != nil {
		return nil, groupProblem(err)
	}
	if err := h.Access.Can(ctx, "roster.enrolment."+action, access.Target{}); err != nil {
		return nil, groupProblem(err)
	}
	row, err := h.Enrolments.Change(ctx, c)
	if err != nil {
		return nil, groupProblem(err)
	}
	return &result[Enrolment]{enrolmentView(row)}, nil
}

func (h *Groups) enrolStudent(ctx context.Context, in *created[EnrolStudentRequest]) (*result[Enrolment], error) {
	b := in.Body
	return h.writeEnrolment(ctx, "create", application.EnrolmentChange{Student: b.StudentID, Semester: b.SemesterID, Group: b.ClassGroupID, From: b.EffectiveFrom, Key: in.Key})
}

func (h *Groups) moveEnrolment(ctx context.Context, in *moveEnrolmentInput) (*result[MovedEnrolment], error) {
	current, err := h.writeEnrolment(ctx, "move", application.EnrolmentChange{ID: in.EnrolmentID, Version: version(in.IfMatch), From: in.Body.EffectiveFrom, Group: in.Body.ClassGroupID})
	if err != nil {
		return nil, err
	}
	out := MovedEnrolment{Enrolment: current.Body}
	// The store returns the effective placement after saving the requested revision.
	if current.Body.EffectiveFrom.Before(in.Body.EffectiveFrom) {
		out.Planned = &in.Body
	}
	return &result[MovedEnrolment]{Body: out}, nil
}
func (h *Groups) cancelEnrolment(ctx context.Context, in *cancelEnrolmentInput) (*result[Enrolment], error) {
	return h.writeEnrolment(ctx, "cancel", application.EnrolmentChange{ID: in.EnrolmentID, Version: version(in.IfMatch), Note: in.Body.Note})
}

func (h *Groups) listEnrolments(ctx context.Context, in *listEnrolmentsInput) (*result[EnrolmentPage], error) {
	if err := h.checkCore(ctx, false); err != nil {
		return nil, groupProblem(err)
	}
	today := value.Today(h.Use.Clock)
	f, err := h.Access.Filter(ctx, enrolmentRead, today)
	if err != nil {
		return nil, groupProblem(err)
	}
	semester, _ := value.ParseID(in.SemesterID)
	group, _ := value.ParseID(in.ClassGroupID)
	rows, err := h.Enrolments.List(ctx, application.EnrolmentQuery{Semester: semester, Group: group, Search: in.Q, Status: in.Status, On: today, All: f.All, Allowed: f.ClassGroups})
	if err != nil {
		return nil, groupProblem(err)
	}
	rows, next, err := page(rows, in.PageParams, func(r application.EnrolmentRow) value.ID { return r.ID })
	if err != nil {
		return nil, err
	}
	items := make([]Enrolment, len(rows))
	for i, r := range rows {
		items[i] = enrolmentView(r)
	}
	return &result[EnrolmentPage]{EnrolmentPage{Items: items, NextCursor: next}}, nil
}

func (h *Groups) classHistory(ctx context.Context, in *classHistoryInput) (*result[ClassPlacementPage], error) {
	if err := h.checkCore(ctx, false); err != nil {
		return nil, groupProblem(err)
	}
	today := value.Today(h.Use.Clock)
	if err := h.Access.Can(ctx, enrolmentRead, access.Target{StudentID: &in.StudentID, On: today}); err != nil {
		return nil, groupProblem(err)
	}
	rows, err := h.Enrolments.History(ctx, in.StudentID)
	if err != nil {
		return nil, groupProblem(err)
	}
	rows, next, err := page(rows, in.PageParams, func(r domain.Placement) value.ID { return r.ID })
	if err != nil {
		return nil, err
	}
	items := make([]ClassPlacement, len(rows))
	for i, r := range rows {
		item := ClassPlacement{EnrolmentID: r.Enrolment, SchoolYearName: r.YearName, SemesterNumber: r.Number, ClassGroupID: r.Group, ClassGroupName: r.GroupName, EffectiveFrom: r.From}
		if r.Through.Before(today) || r.From.After(today) || r.Reason != "" {
			item.EffectiveTo = new(r.Through.String())
		}
		if r.Reason != "" {
			item.EndReason = new(EnrolmentEndReason(r.Reason))
		}
		items[i] = item
	}
	return &result[ClassPlacementPage]{ClassPlacementPage{Items: items, NextCursor: next}}, nil
}
