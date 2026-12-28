package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// versioned lists the error statuses an If-Match write adds to the defaults.
func versioned() []int { return []int{412, 428, 409} }

type TransferPath struct {
	TransferID value.ID `path:"transferId" format:"uuid" maxLength:"36" doc:"Incoming transfer ID."`
}

type LinkPath struct {
	LinkID value.ID `path:"linkId" format:"uuid" maxLength:"36" doc:"Guardian link ID."`
}

type AssignmentPath struct {
	AssignmentID value.ID `path:"assignmentId" format:"uuid" maxLength:"36" doc:"Staff assignment ID."`
}

type SearchQuery struct {
	Q string `query:"q" minLength:"2" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Search by name or identifier."`
}

func (*SearchQuery) Resolve(ctx huma.Context) []error { return server.ResolveSearch(ctx) }

type listStudentsInput struct {
	server.PageParams
	SearchQuery
	Status string `query:"status" enum:"active,transferred_out,graduated,withdrawn" default:"active" doc:"Only students with this status."`
}

type createStudentInput struct {
	CreationHeaders
	Body CreateStudentRequest
}

type updateStudentInput struct {
	StudentPath
	VersionHeaders
	Body UpdateStudentRequest
}

type listStatusHistoryInput struct {
	StudentPath
	server.PageParams
}

type versionedStudent[B any] struct {
	StudentPath
	VersionHeaders
	Body B
}

type listIncomingTransfersInput struct {
	server.PageParams
	Status string `query:"status" enum:"pending,accepted,declined,expired,cancelled" default:"pending" doc:"Only offers with this status."`
}

type acceptTransferInput struct {
	TransferPath
	CreationHeaders
	Body AcceptTransferRequest
}

type declineTransferInput struct {
	TransferPath
	VersionHeaders
	Body ReasonRequest
}

type listGuardiansInput struct {
	server.PageParams
	SearchQuery
	Authority string `query:"authority" enum:"unverified" doc:"Only guardians whose authority over an active student still has to be checked. Authorised operators only."`
}

type guardianResponseHeaders struct{ response huma.Context }

func (in *guardianResponseHeaders) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }
func (in *guardianResponseHeaders) replayed(replayed bool) {
	if replayed && in.response != nil {
		in.response.SetHeader("Idempotent-Replayed", "true")
	}
}

type createGuardianInput struct {
	guardianResponseHeaders
	CreationHeaders
	Body CreateGuardianRequest
}

type updateGuardianInput struct {
	GuardianPath
	VersionHeaders
	Body UpdateGuardianRequest
}

type matchGuardiansInput struct {
	guardianResponseHeaders
	Body GuardianMatchRequest
}

type listStudentGuardiansInput struct {
	StudentPath
	server.PageParams
	IncludeEnded bool `query:"includeEnded" default:"false" doc:"Include ended links."`
}

type linkGuardianInput struct {
	guardianResponseHeaders
	StudentPath
	CreationHeaders
	Body LinkGuardianRequest
}

type updateGuardianLinkInput struct {
	LinkPath
	VersionHeaders
	Body UpdateGuardianLinkRequest
}

type endGuardianLinkInput struct {
	LinkPath
	VersionHeaders
	Body ReasonRequest
}

type pinInput[B any] struct {
	guardianResponseHeaders
	GuardianPath
	CreationHeaders
	Body B
}

type listStaffInput struct {
	server.PageParams
	SearchQuery
	Position     string `query:"position" enum:"principal,vice_principal,teacher,treasurer,administration,operator,counselor,librarian,support,other" doc:"Only staff with this active position."`
	IncludeEnded bool   `query:"includeEnded" default:"false" doc:"Include staff whose assignments all ended."`
}

type createStaffInput struct {
	CreationHeaders
	Body CreateStaffRequest
}

type updateStaffInput struct {
	StaffPath
	VersionHeaders
	Body UpdateStaffRequest
}

type matchStaffInput struct {
	Body     StaffMatchRequest
	response huma.Context
}

type createStaffAssignmentInput struct {
	CreationHeaders
	Body CreateStaffAssignmentRequest
}

type updateStaffAssignmentInput struct {
	AssignmentPath
	VersionHeaders
	Body UpdateStaffAssignmentRequest
}

type endStaffAssignmentInput struct {
	AssignmentPath
	VersionHeaders
	Body EndStaffAssignmentRequest
}

// RegisterContracts describes the people operations without enabling them.
func RegisterContracts(c app.Contracts) { (&Students{}).RegisterContracts(c) }
func (h *Students) RegisterContracts(c app.Contracts) {
	h.registerStudents(c)
	h.registerTransfers(c)
	h.registerGuardians(c)
	h.registerStaff(c)
	documentProblems(c.Unit)
}

func (h *Students) registerStudents(c app.Contracts) {
	app.Handle[listStudentsInput, result[StudentSummaryPage]](c, "unit", "people.student.list", huma.Operation{
		OperationID: "listStudents", Method: "GET", Path: "/students",
		Summary: "List students", Description: "Active students by default, ordered by normalized name and ID.",
	}, h.listStudents)
	app.Handle[createStudentInput, result[StudentSummary]](c, "unit", "people.student.create", huma.Operation{
		OperationID: "createStudent", Method: "POST", Path: "/students",
		Summary:     "Create student",
		Description: "Create student. Problems: duplicate-nisn, duplicate-nis, possible-duplicate, student-quota-exceeded.",
		Errors:      []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Create student."},
	}, h.createStudent)
	app.Handle[StudentPath, result[Student]](c, "unit", "people.student.read", huma.Operation{
		OperationID: "getStudent", Method: "GET", Path: "/students/{studentId}",
		Summary: "Get student", Description: "A sensitive read, audited before it returns. Problems: audit-unavailable.",
	}, h.getStudent)
	app.Handle[StudentPath, result[StudentNIK]](c, "unit", "people.student.reveal", huma.Operation{
		OperationID: "revealStudentNik", Method: "GET", Path: "/students/{studentId}/nik",
		Summary: "Reveal student NIK", Description: "Audited before it returns. Problems: audit-unavailable.",
	}, h.revealStudentNik)
	app.Handle[updateStudentInput, result[StudentSummary]](c, "unit", "people.student.update", huma.Operation{
		OperationID: "updateStudent", Method: "PATCH", Path: "/students/{studentId}",
		Summary: "Update student", Description: "Update student. Problems: student-read-only, duplicate-nisn, duplicate-nis.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Update student."},
	}, h.updateStudent)
	app.Handle[listStatusHistoryInput, result[StatusEntryPage]](c, "unit", "people.student.read", huma.Operation{
		OperationID: "listStudentStatusHistory", Method: "GET", Path: "/students/{studentId}/status-history",
		Summary: "List student status history", Description: "Newest effective date first, then newest entry, then ID.",
	}, h.listStudentStatusHistory)
	app.Handle[versionedStudent[TransferOutRequest], result[Student]](c, "unit", "people.student.transfer", huma.Operation{
		OperationID: "transferStudentOut", Method: "POST", Path: "/students/{studentId}/transfer-out",
		Summary: "Transfer student out", Description: "Transfer student out. Problems: student-read-only, destination-unit-invalid.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Transfer student out."},
	}, h.transferStudentOut)
	app.Handle[versionedStudent[GraduateRequest], result[StudentSummary]](c, "unit", "people.student.graduate", huma.Operation{
		OperationID: "graduateStudent", Method: "POST", Path: "/students/{studentId}/graduate",
		Summary: "Graduate student", Description: "Graduate student. Problems: student-read-only.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Graduate student."},
	}, h.graduateStudent)
	app.Handle[versionedStudent[WithdrawRequest], result[StudentSummary]](c, "unit", "people.student.withdraw", huma.Operation{
		OperationID: "withdrawStudent", Method: "POST", Path: "/students/{studentId}/withdraw",
		Summary: "Withdraw student", Description: "Withdraw student. Problems: student-read-only.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Withdraw student."},
	}, h.withdrawStudent)
	app.Handle[versionedStudent[ReinstateRequest], result[Student]](c, "unit", "people.student.reinstate", huma.Operation{
		OperationID: "reinstateStudent", Method: "POST", Path: "/students/{studentId}/reinstate",
		Summary:     "Reinstate student",
		Description: "Reinstate student. Problems: student-not-reinstatable, transfer-already-accepted, student-quota-exceeded.",
		Errors:      versioned(), RequestBody: &huma.RequestBody{Description: "Reinstate student."},
	}, h.reinstateStudent)
}

func (h *Students) registerTransfers(c app.Contracts) {
	app.Handle[struct{}, result[TransferUnitPage]](c, "unit", "people.transfer.read", huma.Operation{
		OperationID: "listTransferUnits", Method: "GET", Path: "/transfer-units",
		Summary: "List transfer units", Description: "The other units of the unit's foundation, by name and ID.",
	}, h.listTransferUnits)
	app.Handle[listIncomingTransfersInput, result[IncomingTransferPage]](c, "unit", "people.transfer.read", huma.Operation{
		OperationID: "listIncomingTransfers", Method: "GET", Path: "/incoming-transfers",
		Summary: "List incoming transfers", Description: "Pending offers by default, newest first, then ID.",
	}, h.listIncomingTransfers)
	app.Handle[TransferPath, result[IncomingTransfer]](c, "unit", "people.transfer.read", huma.Operation{
		OperationID: "getIncomingTransfer", Method: "GET", Path: "/incoming-transfers/{transferId}",
		Summary: "Get incoming transfer", Description: "A sensitive read, audited before it returns. Problems: audit-unavailable.",
	}, h.getIncomingTransfer)
	app.Handle[acceptTransferInput, result[Student]](c, "unit", "people.transfer.accept", huma.Operation{
		OperationID: "acceptIncomingTransfer", Method: "POST", Path: "/incoming-transfers/{transferId}/accept",
		Summary:     "Accept incoming transfer",
		Description: "Accept incoming transfer. Problems: transfer-not-pending, duplicate-nisn, duplicate-nis, student-quota-exceeded.",
		Errors:      []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Accept incoming transfer."},
	}, h.acceptIncomingTransfer)
	app.Handle[declineTransferInput, result[IncomingTransfer]](c, "unit", "people.transfer.decline", huma.Operation{
		OperationID: "declineIncomingTransfer", Method: "POST", Path: "/incoming-transfers/{transferId}/decline",
		Summary: "Decline incoming transfer", Description: "Decline incoming transfer. Problems: transfer-not-pending.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Decline incoming transfer."},
	}, h.declineIncomingTransfer)
}

func (h *Students) registerGuardians(c app.Contracts) {
	app.Handle[listGuardiansInput, result[GuardianSummaryPage]](c, "unit", "people.guardian.list", huma.Operation{
		OperationID: "listGuardians", Method: "GET", Path: "/guardians",
		Summary: "List guardians", Description: "Guardians with an active link in the unit, ordered by normalized name and ID.",
	}, h.listGuardians)
	app.Handle[createGuardianInput, result[Guardian]](c, "unit", "people.guardian.create", huma.Operation{
		OperationID: "createGuardian", Method: "POST", Path: "/guardians",
		Summary:     "Create guardian",
		Description: "Create guardian. Problems: guardian-exists, possible-duplicate-guardian, student-read-only.",
		Errors:      []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Create guardian."},
	}, h.createGuardian)
	app.Handle[GuardianPath, result[Guardian]](c, "unit", "people.guardian.read", huma.Operation{
		OperationID: "getGuardian", Method: "GET", Path: "/guardians/{guardianId}",
		Summary: "Get guardian", Description: "A sensitive read, audited before it returns. Problems: audit-unavailable.",
	}, h.getGuardian)
	app.Handle[updateGuardianInput, result[Guardian]](c, "unit", "people.guardian.update", huma.Operation{
		OperationID: "updateGuardian", Method: "PATCH", Path: "/guardians/{guardianId}",
		Summary: "Update guardian", Description: "Update guardian for every unit. Problems: guardian-exists.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Update guardian."},
	}, h.updateGuardian)
	app.Handle[matchGuardiansInput, result[GuardianMatchList]](c, "unit", "people.guardian.match", huma.Operation{
		OperationID: "matchGuardians", Method: "POST", Path: "/guardians/match",
		Summary: "Match guardians", Description: "POST keeps identifiers out of URLs. Rate-limited. Problems: no-guardian-match, rate-limited.",
		RequestBody: &huma.RequestBody{Description: "Match guardians."},
	}, h.matchGuardians)
	app.Handle[listStudentGuardiansInput, result[GuardianLinkPage]](c, "unit", "people.guardian.read", huma.Operation{
		OperationID: "listStudentGuardians", Method: "GET", Path: "/students/{studentId}/guardians",
		Summary: "List student guardians", Description: "Primary first, then oldest link, then ID.",
	}, h.listStudentGuardians)
	app.Handle[linkGuardianInput, result[GuardianLink]](c, "unit", "people.guardian_link.create", huma.Operation{
		OperationID: "linkGuardian", Method: "POST", Path: "/students/{studentId}/guardians",
		Summary:     "Link guardian",
		Description: "Link guardian. Problems: guardian-already-linked, match-token-invalid, student-read-only.",
		Errors:      []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Link guardian."},
	}, h.linkGuardian)
	app.Handle[updateGuardianLinkInput, result[GuardianLink]](c, "unit", "people.guardian_link.update", huma.Operation{
		OperationID: "updateGuardianLink", Method: "PATCH", Path: "/guardian-links/{linkId}",
		Summary: "Update guardian link", Description: "Update guardian link. Problems: link-ended, student-read-only.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Update guardian link."},
	}, h.updateGuardianLink)
	app.Handle[endGuardianLinkInput, result[GuardianLink]](c, "unit", "people.guardian_link.end", huma.Operation{
		OperationID: "endGuardianLink", Method: "POST", Path: "/guardian-links/{linkId}/end",
		Summary: "End guardian link", Description: "End guardian link. Problems: link-ended.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "End guardian link."},
	}, h.endGuardianLink)
	app.Handle[pinInput[SetPINRequest], result[PINState]](c, "unit", "people.guardian.set_pin", huma.Operation{
		OperationID: "setGuardianPin", Method: "POST", Path: "/guardians/{guardianId}/pin",
		Summary: "Set guardian PIN", Description: "Set guardian PIN. Problems: pin-already-set, pin-mismatch, pin-too-simple.",
		Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Set guardian PIN."},
	}, h.setGuardianPin)
	app.Handle[pinInput[ResetPINRequest], result[PINState]](c, "unit", "people.guardian.reset_pin", huma.Operation{
		OperationID: "resetGuardianPin", Method: "POST", Path: "/guardians/{guardianId}/pin/reset",
		Summary: "Reset guardian PIN", Description: "Reset guardian PIN. Problems: pin-not-set, pin-mismatch, pin-too-simple.",
		Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Reset guardian PIN."},
	}, h.resetGuardianPin)
}

func (h *Students) registerStaff(c app.Contracts) {
	app.Handle[listStaffInput, result[StaffSummaryPage]](c, "unit", "people.staff.list", huma.Operation{
		OperationID: "listStaff", Method: "GET", Path: "/staff",
		Summary: "List staff", Description: "Staff with an active assignment by default, ordered by normalized name and ID.",
	}, h.listStaff)
	app.Handle[createStaffInput, result[Staff]](c, "unit", "people.staff.create", huma.Operation{
		OperationID: "createStaff", Method: "POST", Path: "/staff",
		Summary: "Create staff", Description: "Create staff. Problems: staff-exists.",
		Errors: []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Create staff."},
	}, h.createStaff)
	app.Handle[StaffPath, result[Staff]](c, "unit", "people.staff.read", huma.Operation{
		OperationID: "getStaff", Method: "GET", Path: "/staff/{staffId}",
		Summary: "Get staff", Description: "A sensitive read, audited before it returns. Problems: audit-unavailable.",
	}, h.getStaff)
	app.Handle[updateStaffInput, result[Staff]](c, "unit", "people.staff.update", huma.Operation{
		OperationID: "updateStaff", Method: "PATCH", Path: "/staff/{staffId}",
		Summary: "Update staff", Description: "Update staff. Problems: staff-exists.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Update staff."},
	}, h.updateStaff)
	app.Handle[matchStaffInput, result[StaffMatch]](c, "unit", "people.staff.match", huma.Operation{
		OperationID: "matchStaff", Method: "POST", Path: "/staff/match",
		Summary: "Match staff", Description: "POST keeps identifiers out of URLs. Rate-limited. Problems: no-staff-match, rate-limited.",
		RequestBody: &huma.RequestBody{Description: "Match staff."},
	}, h.matchStaff)
	app.Handle[createStaffAssignmentInput, result[StaffAssignment]](c, "unit", "people.staff_assignment.create", huma.Operation{
		OperationID: "createStaffAssignment", Method: "POST", Path: "/staff-assignments",
		Summary: "Create staff assignment", Description: "Create staff assignment. Problems: assignment-exists, match-token-invalid.",
		Errors: []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Create staff assignment."},
	}, h.createStaffAssignment)
	app.Handle[updateStaffAssignmentInput, result[StaffAssignment]](c, "unit", "people.staff_assignment.update", huma.Operation{
		OperationID: "updateStaffAssignment", Method: "PATCH", Path: "/staff-assignments/{assignmentId}",
		Summary: "Update staff assignment", Description: "Update staff assignment. Problems: assignment-exists, assignment-ended.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Update staff assignment."},
	}, h.updateStaffAssignment)
	app.Handle[endStaffAssignmentInput, result[StaffAssignment]](c, "unit", "people.staff_assignment.end", huma.Operation{
		OperationID: "endStaffAssignment", Method: "POST", Path: "/staff-assignments/{assignmentId}/end",
		Summary: "End staff assignment", Description: "End staff assignment. Problems: assignment-ended.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "End staff assignment."},
	}, h.endStaffAssignment)
	h.registerCards(c)
	h.registerBiodata(c)
	h.registerCustomFields(c)
}
