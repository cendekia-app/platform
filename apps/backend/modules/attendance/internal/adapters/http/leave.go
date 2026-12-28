package http

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// LeaveDays are the kind and the days of an absence.
type LeaveDays struct {
	Kind  string     `json:"kind" enum:"sakit,izin" maxLength:"5" doc:"The mark the notice stands for."`
	First value.Date `json:"firstDay" format:"date" maxLength:"10"`
	Last  value.Date `json:"lastDay" format:"date" maxLength:"10" doc:"Equal to firstDay for one day."`
}

func (LeaveDays) SchemaDescription() string { return "The kind and the days of an absence." }

// PupilLeave is what the register says about a notice: the kind and the days, without the reason.
type PupilLeave struct{ LeaveDays }

func (PupilLeave) SchemaDescription() string {
	return "A guardian's notice for this day, without its reason."
}

// NewLeaveNotice is what a guardian fills in.
type NewLeaveNotice struct {
	LeaveDays
	Reason string `json:"reason" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"Plain text."`
}

func (NewLeaveNotice) SchemaDescription() string {
	return "A guardian's word that the child is sick or away."
}

// LeaveNotice is a notice as its writer sees it.
type LeaveNotice struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	NewLeaveNotice
	SentAt    time.Time `json:"sentAt" maxLength:"40"`
	Cancelled bool      `json:"cancelled"`
	CanCancel bool      `json:"canCancel" doc:"False once the last day has passed or the notice is cancelled."`
}

func (LeaveNotice) SchemaDescription() string { return "A leave notice of the caller." }

// ChildLeaveNotices are the guardian's own notices about one child.
type ChildLeaveNotices struct {
	Items    []LeaveNotice `json:"items" maxItems:"50" nullable:"false"`
	Today    value.Date    `json:"today" format:"date" maxLength:"10"`
	Earliest value.Date    `json:"earliestDay" format:"date" maxLength:"10" doc:"The first day a new notice may start on."`
	Latest   value.Date    `json:"latestDay" format:"date" maxLength:"10" doc:"The last day a new notice may start on."`
}

func (ChildLeaveNotices) SchemaDescription() string {
	return "The caller's own leave notices about the child, newest first."
}

// ClassLeaveNotice is a notice as the school reads it.
type ClassLeaveNotice struct {
	ID          value.ID `json:"id" format:"uuid" maxLength:"36"`
	StudentID   value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string   `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassID     value.ID `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName   string   `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	NewLeaveNotice
	SentAt  time.Time    `json:"sentAt" maxLength:"40"`
	ToCheck []value.Date `json:"daysToCheck" format:"date" maxLength:"10" maxItems:"31" nullable:"false" doc:"Days recorded as alpa that can still be corrected."`
}

func (ClassLeaveNotice) SchemaDescription() string {
	return "A guardian's leave notice for a child of the caller's class."
}

// ClassLeaveNotices holds the notices of the last two weeks and those to come.
type ClassLeaveNotices struct {
	Items []ClassLeaveNotice `json:"items" maxItems:"500" nullable:"false"`
}

func (ClassLeaveNotices) SchemaDescription() string {
	return "Leave notices of the caller's classes, those to check first."
}

type (
	sendLeaveInput struct {
		Key
		Body NewLeaveNotice
	}
	cancelLeaveInput struct {
		ID value.ID `path:"noticeId" format:"uuid" maxLength:"36" doc:"A leave notice of the caller."`
	}
	sentLeave struct {
		Cache  string `header:"Cache-Control" enum:"private, no-store" doc:"Private attendance data cannot be cached."`
		Replay string `header:"Idempotent-Replayed" enum:"true" doc:"True for an accepted retry."`
		Body   LeaveNotice
	}
)

func (h Handler) leaveContracts(c app.Contracts) {
	const path = "/family/leave-notices"
	app.Handle[struct{}, Result[ClassLeaveNotices]](c, "unit", "attendance.leave_notice.read", huma.Operation{
		OperationID: "listLeaveNotices", Method: "GET", Path: "/leave-notices", Summary: "List guardians' leave notices",
		Description: "Of the classes the caller may open today, from two weeks ago on. The read is audited. Problems: attendance-off, leave-notices-off, attendance-no-staff-record, attendance-semester-missing, attendance-source-unavailable.", Errors: []int{409, 422},
	}, h.classLeaves)
	app.Handle[struct{}, Result[ChildLeaveNotices]](c, app.ChildScope, "attendance.leave_notice.read", huma.Operation{
		OperationID: "listChildLeaveNotices", Method: "GET", Path: path, Summary: "List one's own leave notices about a child",
		Description: "Only what the caller sent. Problems: child-not-found, attendance-off, leave-notices-off.",
	}, h.childLeaves)
	app.Handle[sendLeaveInput, sentLeave](c, app.ChildScope, "attendance.leave_notice.create", huma.Operation{
		OperationID: "createChildLeaveNotice", Method: "POST", Path: path, Summary: "Tell the school that a child is sick or away", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The days and the reason."},
		Description: "Nobody approves it; the teacher's mark counts. Problems: child-not-found, attendance-off, leave-notices-off, leave-days-out-of-range, leave-reason-invalid, idempotency-key-reused.",
	}, h.sendLeave)
	app.Handle[cancelLeaveInput, sentLeave](c, app.ChildScope, "attendance.leave_notice.cancel", huma.Operation{
		OperationID: "cancelChildLeaveNotice", Method: "POST", Path: path + "/{noticeId}/cancel", Summary: "Cancel a leave notice",
		Description: "A register that was already sent stays as it is. Cancelling twice gives the same answer. Problems: child-not-found, attendance-off, leave-notices-off, leave-notice-unknown, leave-notice-over.", Errors: []int{404, 409},
	}, h.cancelLeave)
}

func leaveDays(l domain.Leave) LeaveDays {
	return LeaveDays{Kind: l.Kind, First: l.First, Last: l.Last}
}

func pupilLeave(leaves map[value.ID]domain.Leave, pupil value.ID) *PupilLeave {
	l, ok := leaves[pupil]
	if !ok {
		return nil
	}
	return &PupilLeave{leaveDays(l)}
}

func (h Handler) classLeaves(ctx context.Context, _ *struct{}) (*Result[ClassLeaveNotices], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.Leaves(ctx)
	if err != nil {
		return nil, problem(err)
	}
	body := ClassLeaveNotices{Items: make([]ClassLeaveNotice, len(rows))}
	for i, l := range rows {
		body.Items[i] = classLeave(l)
	}
	out := private(body)
	return &out, nil
}

func classLeave(l application.ClassLeave) ClassLeaveNotice {
	return ClassLeaveNotice{
		ID: l.ID, StudentID: l.Student, StudentName: l.Pupil.Name, ClassID: l.Class.ID, ClassName: l.Class.Name,
		NewLeaveNotice: NewLeaveNotice{leaveDays(l.Leave), l.Reason}, SentAt: l.SentAt, ToCheck: l.ToCheck,
	}
}

func (h Handler) childLeaves(ctx context.Context, _ *struct{}) (*Result[ChildLeaveNotices], error) {
	if h.leave == nil {
		return nil, errNoDatabase
	}
	rows, err := h.leave.List(ctx)
	if err != nil {
		return nil, problem(err)
	}
	today := h.leave.Today()
	body := ChildLeaveNotices{
		Items: make([]LeaveNotice, len(rows)), Today: today,
		Earliest: today.AddDays(-domain.LeaveDaysBack), Latest: today.AddDays(domain.LeaveDaysAhead),
	}
	for i, l := range rows {
		body.Items[i] = leaveNotice(l, today)
	}
	out := private(body)
	return &out, nil
}

func leaveNotice(l domain.Leave, today value.Date) LeaveNotice {
	return LeaveNotice{
		ID: l.ID, NewLeaveNotice: NewLeaveNotice{leaveDays(l), l.Reason}, SentAt: l.SentAt,
		Cancelled: l.Cancelled, CanCancel: !l.Cancelled && !l.Last.Before(today),
	}
}

func (h Handler) sendLeave(ctx context.Context, in *sendLeaveInput) (*sentLeave, error) {
	if h.leave == nil {
		return nil, errNoDatabase
	}
	l, again, err := h.leave.Send(ctx, domain.Leave{Kind: in.Body.Kind, First: in.Body.First, Last: in.Body.Last, Reason: in.Body.Reason}, in.Key.Key)
	if err != nil {
		return nil, problem(err)
	}
	out := &sentLeave{Cache: noStore, Body: leaveNotice(l, h.leave.Today())}
	if again {
		out.Replay = "true"
	}
	return out, nil
}

func (h Handler) cancelLeave(ctx context.Context, in *cancelLeaveInput) (*sentLeave, error) {
	if h.leave == nil {
		return nil, errNoDatabase
	}
	l, err := h.leave.Cancel(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return &sentLeave{Cache: noStore, Body: leaveNotice(l, h.leave.Today())}, nil
}
