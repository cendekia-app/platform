package http

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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
	Items []HeldRegister `json:"items" maxItems:"500" nullable:"false"`
	More  bool           `json:"more" doc:"More days wait than are listed."`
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
		Cache  string `header:"Cache-Control" enum:"private, no-store" doc:"Private attendance data cannot be cached."`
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

func (h Handler) requests(context.Context, *requestsInput) (*Result[CorrectionRequests], error) {
	return nil, errNoDatabase
}

func (h Handler) held(context.Context, *heldInput) (*Result[HeldRegisters], error) {
	return nil, errNoDatabase
}

func (h Handler) propose(context.Context, *proposeInput) (*requested, error) {
	return nil, errNoDatabase
}

func (h Handler) decide(context.Context, *decideInput) (*requested, error) {
	return nil, errNoDatabase
}

func (h Handler) reviewContracts(c app.Contracts) {
	app.Handle[requestsInput, Result[CorrectionRequests]](c, "unit", "attendance.correction_request.read", huma.Operation{
		OperationID: "listAttendanceCorrectionRequests", Method: "GET", Path: "/correction-requests", Summary: "Lihat pengajuan koreksi",
		Description: "Newest first. A homeroom teacher sees their own requests of their classes. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-source-unavailable.", Errors: []int{404, 409},
	}, h.requests)
	app.Handle[proposeInput, requested](c, "unit", "attendance.correction_request.create", huma.Operation{
		OperationID: "createAttendanceCorrectionRequest", Method: "POST", Path: "/registers/{registerId}/correction-requests", Summary: "Ajukan koreksi presensi",
		Description: "Proposes a late correction, or the replacement or voiding of a held register. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-calendar-unconfirmed, attendance-source-unavailable, attendance-day-closed, attendance-roster-mismatch, attendance-basis-conflict, attendance-version-conflict, attendance-request-pending, attendance-not-held, attendance-exception-open, idempotency-key-reused.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "The proposal."}, Errors: []int{404, 409, 412, 422, 428},
	}, h.propose)
	app.Handle[decideInput, requested](c, "unit", "attendance.correction_request.decide", huma.Operation{
		OperationID: "decideAttendanceCorrectionRequest", Method: "POST", Path: "/correction-requests/{correctionRequestId}/decide", Summary: "Putuskan pengajuan koreksi",
		Description: "A principal other than the maker approves or rejects. A proposal that no longer fits the register turns stale. Problems: attendance-off, attendance-class-unknown, attendance-maker-checker, attendance-request-decided, attendance-version-conflict, attendance-source-unavailable, idempotency-key-reused.",
		RequestBody: &huma.RequestBody{Description: "The decision."}, Errors: []int{404, 409, 412, 422, 428},
	}, h.decide)
	app.Handle[heldInput, Result[HeldRegisters]](c, "unit", "attendance.correction_request.read", huma.Operation{
		OperationID: "listAttendanceHeldRegisters", Method: "GET", Path: "/held-registers", Summary: "Lihat presensi yang perlu ditinjau",
		Description: "Class days whose register is held or voided. Problems: attendance-off, attendance-semester-missing, attendance-no-staff-record, attendance-source-unavailable.", Errors: []int{404, 409, 422},
	}, h.held)
}
