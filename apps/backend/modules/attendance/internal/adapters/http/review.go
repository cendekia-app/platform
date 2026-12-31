package http

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// CorrectionRequest is a proposed revision that a principal other than its maker decides.
type CorrectionRequest struct {
	ID          value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Register    value.ID      `json:"registerId" format:"uuid" maxLength:"36"`
	Class       value.ID      `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName   string        `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Day         value.Date    `json:"day" format:"date" maxLength:"10"`
	BaseVersion int32         `json:"baseVersion" minimum:"1" maximum:"2147483647"`
	Kind        string        `json:"kind" enum:"amend,rebase,void" maxLength:"6"`
	Reason      string        `json:"reason" enum:"entry_error,guardian_confirmation,reviewed_evidence,roster_change,calendar_change" maxLength:"21"`
	Status      string        `json:"status" enum:"pending,approved,rejected,stale" maxLength:"8"`
	Version     int32         `json:"version" minimum:"1" maximum:"2147483647"`
	CreatedAt   time.Time     `json:"createdAt" format:"date-time"`
	Maker       string        `json:"makerName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Mine        bool          `json:"mine" doc:"The caller made it, so the caller cannot decide it."`
	Closed      bool          `json:"yearClosed" doc:"The school year of the day has closed, so the request can only be rejected."`
	Marks       []domain.Mark `json:"marks,omitempty" maxItems:"200" doc:"Proposed marks of the whole class; absent for a void."`
}

// CorrectionRequests is one page of requests, newest first.
type CorrectionRequests struct {
	Items []CorrectionRequest `json:"items" maxItems:"200" nullable:"false"`
	Next  string              `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[a-f0-9-]+$"`
}

// HeldRegister is a class day whose register was set aside.
type HeldRegister struct {
	Register  value.ID   `json:"registerId" format:"uuid" maxLength:"36"`
	Class     value.ID   `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName string     `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Day       value.Date `json:"day" format:"date" maxLength:"10"`
	State     string     `json:"state" enum:"held,voided" maxLength:"6"`
	Pending   bool       `json:"pending" doc:"A request for this register awaits a decision."`
}

// HeldRegisters lists the class days of a semester that wait for review, newest first.
type HeldRegisters struct {
	Items  []HeldRegister `json:"items" maxItems:"500" nullable:"false"`
	More   bool           `json:"more" doc:"More days wait than are listed."`
	Closed bool           `json:"yearClosed" doc:"The school year has closed, so these days can no longer be opened or changed."`
}

// Proposal is a full replacement, or a request to set a held register aside.
type Proposal struct {
	Class  value.ID      `json:"classGroupId" format:"uuid" maxLength:"36"`
	Day    value.Date    `json:"day" format:"date" maxLength:"10"`
	Basis  string        `json:"basis" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]{64}$"`
	Kind   string        `json:"kind" enum:"amend,rebase,void" maxLength:"6"`
	Reason string        `json:"reason" enum:"entry_error,guardian_confirmation,reviewed_evidence,roster_change,calendar_change" maxLength:"21"`
	Marks  []domain.Mark `json:"marks,omitempty" maxItems:"200" doc:"Required unless the kind is void."`
}

// Decision is a principal's answer to a request.
type Decision struct {
	Decision string `json:"decision" enum:"approve,reject" maxLength:"7"`
	Reason   string `json:"reason" enum:"entry_error,guardian_confirmation,reviewed_evidence,roster_change,calendar_change" maxLength:"21"`
}

func (CorrectionRequest) SchemaDescription() string {
	return "A proposal that waits for, or had, a second person."
}
func (CorrectionRequests) SchemaDescription() string { return "Correction requests, newest first." }
func (HeldRegister) SchemaDescription() string       { return "One class day to review." }
func (HeldRegisters) SchemaDescription() string      { return "Held and voided class days." }
func (Proposal) SchemaDescription() string           { return "A proposed revision." }
func (Decision) SchemaDescription() string           { return "Approve or reject." }

type (
	requestsInput struct {
		Status string `query:"status" enum:"pending,approved,rejected,stale" maxLength:"8"`
		Class  string `query:"classGroupId" format:"uuid" maxLength:"36"`
		Cursor string `query:"cursor" maxLength:"36" pattern:"^[a-f0-9-]+$"`
		Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50"`
	}
	heldInput struct {
		Semester value.ID `query:"semesterId" required:"true" format:"uuid" maxLength:"36" doc:"Semester ID."`
	}
	proposeInput struct {
		Key
		Register value.ID `path:"registerId" format:"uuid" maxLength:"36" doc:"Register ID."`
		Match    string   `header:"If-Match" required:"true" pattern:"^\"[1-9][0-9]{0,9}\"$" maxLength:"12" doc:"Quoted revision number."`
		Body     Proposal
	}
	decideInput struct {
		Key
		ID    value.ID `path:"correctionRequestId" format:"uuid" maxLength:"36" doc:"Correction request ID."`
		Match string   `header:"If-Match" required:"true" pattern:"^\"[1-9][0-9]{0,9}\"$" maxLength:"12" doc:"Quoted request version."`
		Body  Decision
	}
	requested struct {
		Cache  string `header:"Cache-Control" pattern:"^private, no-store$" doc:"Private attendance data cannot be cached."`
		Body   CorrectionRequest
		Replay string `header:"Idempotent-Replayed" enum:"true" doc:"True for an accepted retry."`
	}
)

// Resolve distinguishes an absent version from an invalid one.
func (in *proposeInput) Resolve(_ huma.Context) []error { return needVersion(in.Match) }

// Resolve distinguishes an absent version from an invalid one.
func (in *decideInput) Resolve(_ huma.Context) []error { return needVersion(in.Match) }

func needVersion(match string) []error {
	if match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

func correctionRequest(v application.RequestView) CorrectionRequest {
	return CorrectionRequest{
		ID: v.ID, Register: v.Register, Class: v.Class, ClassName: v.ClassName, Day: v.Day, BaseVersion: v.Base, Kind: v.Kind,
		Reason: v.Reason, Status: v.Status, Version: v.Version, CreatedAt: v.At, Maker: v.MakerName, Mine: v.Mine, Closed: v.YearClosed, Marks: v.Marks,
	}
}

func (h Handler) requests(ctx context.Context, in *requestsInput) (*Result[CorrectionRequests], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	f := application.RequestFilter{Status: in.Status, Limit: in.Limit}
	var class value.ID
	var err error
	if in.Class != "" {
		if class, err = value.ParseID(in.Class); err != nil {
			return nil, problem(domain.ErrDenied)
		}
	}
	if in.Cursor != "" {
		if f.Cursor, err = value.ParseID(in.Cursor); err != nil {
			return nil, app.Problem(422, "Halaman tidak dikenal", nil)
		}
	}
	rows, next, err := h.service.Requests(ctx, f, class)
	if err != nil {
		return nil, problem(err)
	}
	body := CorrectionRequests{Items: make([]CorrectionRequest, len(rows)), Next: next}
	for i, r := range rows {
		body.Items[i] = correctionRequest(r)
	}
	out := private(body)
	return &out, nil
}

func (h Handler) held(ctx context.Context, in *heldInput) (*Result[HeldRegisters], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	list, err := h.service.Held(ctx, in.Semester)
	if err != nil {
		return nil, problem(err)
	}
	body := HeldRegisters{Items: make([]HeldRegister, len(list.Days)), More: list.More, Closed: list.YearClosed}
	for i, r := range list.Days {
		state := "held"
		if r.Voided {
			state = "voided"
		}
		body.Items[i] = HeldRegister{Register: r.Register, Class: r.Class.ID, ClassName: r.Class.Name, Day: r.Day, State: state, Pending: r.Pending}
	}
	out := private(body)
	return &out, nil
}

func (h Handler) propose(ctx context.Context, in *proposeInput) (*requested, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	base, err := version(in.Match)
	if err != nil {
		return nil, err
	}
	b := in.Body
	return answer(h.service.Propose(ctx, application.Proposal{
		Register: in.Register, Class: b.Class, Day: b.Day, Base: base, Basis: b.Basis, Kind: b.Kind, Reason: b.Reason, Key: in.Key.Key, Marks: b.Marks,
	}))
}

func (h Handler) decide(ctx context.Context, in *decideInput) (*requested, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	current, err := version(in.Match)
	if err != nil {
		return nil, err
	}
	return answer(h.service.Decide(ctx, application.Verdict{
		Request: in.ID, Version: current, Decision: in.Body.Decision, Reason: in.Body.Reason, Key: in.Key.Key,
	}))
}

// version reads the number out of a quoted If-Match value.
func version(match string) (int32, error) {
	v, err := strconv.ParseInt(strings.Trim(match, `"`), 10, 32)
	if err != nil {
		return 0, app.Problem(422, "Versi tidak valid", nil)
	}
	return int32(v), nil
}

func answer(done application.Answer, err error) (*requested, error) {
	var stale domain.StaleError
	if errors.As(err, &stale) {
		return nil, app.StaleVersion(stale.Current)
	}
	if err != nil {
		return nil, problem(err)
	}
	out := &requested{Cache: noStore, Body: correctionRequest(done.RequestView)}
	if done.Replay {
		out.Replay = "true"
	}
	return out, nil
}

func (h Handler) reviewContracts(c app.Contracts) {
	app.Handle[requestsInput, Result[CorrectionRequests]](c, "unit", "attendance.correction_request.read", huma.Operation{
		OperationID: "listAttendanceCorrectionRequests", Method: "GET", Path: "/correction-requests", Summary: "Lihat pengajuan koreksi",
		Description: "Newest first. A homeroom teacher sees their own requests of their classes. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-source-unavailable.", Errors: []int{404, 409},
	}, h.requests)
	app.Handle[proposeInput, requested](c, "unit", "attendance.correction_request.create", huma.Operation{
		OperationID: "createAttendanceCorrectionRequest", Method: "POST", Path: "/registers/{registerId}/correction-requests", Summary: "Ajukan koreksi presensi",
		Description: "Proposes a late correction, or the replacement or voiding of a held register. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-calendar-unconfirmed, attendance-source-unavailable, attendance-day-closed, attendance-roster-mismatch, attendance-basis-conflict, version-conflict, attendance-request-pending, attendance-not-held, attendance-window-open, idempotency-key-reused.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The proposal."}, Errors: []int{404, 409, 412, 422, 428},
	}, h.propose)
	app.Handle[decideInput, requested](c, "unit", "attendance.correction_request.decide", huma.Operation{
		OperationID: "decideAttendanceCorrectionRequest", Method: "POST", Path: "/correction-requests/{correctionRequestId}/decide", Summary: "Putuskan pengajuan koreksi",
		Description: "A principal other than the maker approves or rejects. A proposal that no longer fits the register turns stale. Once the school year has closed it can only be rejected. Problems: attendance-off, attendance-class-unknown, same-person-refused, attendance-request-decided, attendance-semester-missing, attendance-calendar-unconfirmed, attendance-day-closed, version-conflict, attendance-source-unavailable, idempotency-key-reused.",
		RequestBody: &huma.RequestBody{Description: "The decision."}, Errors: []int{404, 409, 412, 422, 428},
	}, h.decide)
	app.Handle[heldInput, Result[HeldRegisters]](c, "unit", "attendance.correction_request.read", huma.Operation{
		OperationID: "listAttendanceHeldRegisters", Method: "GET", Path: "/held-registers", Summary: "Lihat presensi yang perlu ditinjau",
		Description: "Class days whose register is held or voided. Problems: attendance-off, attendance-semester-missing, attendance-no-staff-record, attendance-source-unavailable.", Errors: []int{404, 409, 422},
	}, h.held)
}
