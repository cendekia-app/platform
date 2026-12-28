package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// ChildDay is one school day of the child.
type ChildDay struct {
	Day    value.Date `json:"day" format:"date" maxLength:"10"`
	Status string     `json:"status" enum:"hadir,sakit,izin,alpa" maxLength:"5"`
	Late   bool       `json:"late"`
}

func (ChildDay) SchemaDescription() string { return "The child's mark on one school day." }

// ChildAttendance is what a guardian sees of the daily register.
type ChildAttendance struct {
	Arrival     *GateArrival `json:"arrival,omitempty"`
	Present     int          `json:"hadir" minimum:"0" maximum:"200"`
	Sick        int          `json:"sakit" minimum:"0" maximum:"200"`
	Excused     int          `json:"izin" minimum:"0" maximum:"200"`
	Unexcused   int          `json:"alpa" minimum:"0" maximum:"200"`
	Late        int          `json:"late" minimum:"0" maximum:"200" doc:"Included in hadir."`
	Days        []ChildDay   `json:"days" maxItems:"200" nullable:"false" doc:"Newest first. A day without a register is absent from the list."`
	Unexplained []value.Date `json:"unexplained" format:"date" maxLength:"10" maxItems:"15" nullable:"false" doc:"Recent alpa days this guardian has not explained with a leave notice, newest first. Empty for a student."`
}

func (ChildAttendance) SchemaDescription() string {
	return "The child's days of the newest semester with a register."
}

func (h Handler) familyContracts(c app.Contracts) {
	app.Handle[struct{}, Result[ChildAttendance]](c, app.ChildScope, "attendance.guardian_day.read", huma.Operation{
		OperationID: "getChildAttendance", Method: "GET", Path: "/family/attendance", Summary: "Read the attendance of one's own child",
		Description: "The accepted marks of the newest semester that has any. The read is audited. Problems: child-not-found, attendance-off.",
	}, h.childAttendance)
}

func (h Handler) childAttendance(ctx context.Context, _ *struct{}) (*Result[ChildAttendance], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	days, unexplained, err := h.family.Days(ctx)
	if err != nil {
		return nil, problem(err)
	}
	body := ChildAttendance{Days: make([]ChildDay, len(days)), Unexplained: append([]value.Date{}, unexplained...)}
	arrival, err := h.gate.Family(ctx)
	if err != nil {
		return nil, problem(err)
	}
	if arrival != nil {
		body.Arrival = arrivalView(*arrival)
	}
	marks := make([]domain.Mark, len(days))
	for i, day := range days {
		body.Days[i] = ChildDay{Day: day.On, Status: day.Status, Late: day.Late}
		marks[i] = domain.Mark{Status: day.Status, Late: day.Late}
	}
	var t domain.Totals
	t.Add(marks)
	body.Present, body.Sick, body.Excused, body.Unexcused, body.Late = t.Present, t.Sick, t.Excused, t.Unexcused, t.Late
	out := private(body)
	return &out, nil
}
