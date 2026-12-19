package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Position string

func (Position) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Enum: []any{"principal", "vice_principal", "teacher", "treasurer",
		"administration", "operator", "counselor", "librarian", "support", "other"}}
}

type StaffIdentifierCheck struct {
	Kind      string     `json:"kind" enum:"nip,nuptk"`
	Source    string     `json:"source" enum:"bkn,education_authority"`
	CheckedOn value.Date `json:"checkedOn" format:"date" maxLength:"10"`
	Result    string     `json:"result" enum:"confirmed,conflict"`
}

func (StaffIdentifierCheck) SchemaDescription() string {
	return "An operator's check of a staff identifier against its issuing authority."
}

type FirstAssignment struct {
	Position Position   `json:"position"`
	StartsOn value.Date `json:"startsOn" format:"date" maxLength:"10"`
}

func (FirstAssignment) SchemaDescription() string {
	return "The staff member's first position in this unit."
}

type CreateStaffRequest struct {
	IdentifierChecks server.PatchValue[[]StaffIdentifierCheck] `json:"identifierChecks,omitzero" maxItems:"2"`
	FullName         string                                    `json:"fullName" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Gender           Gender                                    `json:"gender"`
	NIK              server.PatchValue[string]                 `json:"nik,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	NIP              server.PatchValue[string]                 `json:"nip,omitzero" maxLength:"18" pattern:"^[0-9]{18}$"`
	NUPTK            server.PatchValue[string]                 `json:"nuptk,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	Email            server.PatchValue[string]                 `json:"email,omitzero" format:"email" maxLength:"254"`
	Phone            server.PatchValue[string]                 `json:"phone,omitzero" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$"`
	Assignment       FirstAssignment                           `json:"assignment"`
}

func (CreateStaffRequest) SchemaDescription() string {
	return "A staff member of the foundation and their first assignment in this unit."
}

// UpdateStaffRequest changes a staff member. A null optional field clears it.
type UpdateStaffRequest struct {
	IdentifierChecks server.PatchValue[[]StaffIdentifierCheck] `json:"identifierChecks,omitzero" maxItems:"2"`
	FullName         server.PatchValue[string]                 `json:"fullName,omitzero" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Gender           server.PatchValue[Gender]                 `json:"gender,omitzero"`
	NIK              server.Clearable[string]                  `json:"nik,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	NIP              server.Clearable[string]                  `json:"nip,omitzero" maxLength:"18" pattern:"^[0-9]{18}$"`
	NUPTK            server.Clearable[string]                  `json:"nuptk,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	Email            server.Clearable[string]                  `json:"email,omitzero" format:"email" maxLength:"254"`
	Phone            server.Clearable[string]                  `json:"phone,omitzero" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$"`
}

func (UpdateStaffRequest) SchemaDescription() string {
	return "Changes to a staff member. Assignments change through their own operations."
}

func (*UpdateStaffRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return atLeastOne(s)
}

type StaffAssignment struct {
	ID       value.ID   `json:"id" format:"uuid" maxLength:"36"`
	StaffID  value.ID   `json:"staffId" format:"uuid" maxLength:"36"`
	Position Position   `json:"position"`
	StartsOn value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn   *string    `json:"endsOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Version  int32      `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (StaffAssignment) SchemaDescription() string {
	return "One position of a staff member in this unit."
}

type StaffSummary struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36"`
	FullName  string     `json:"fullName" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Gender    Gender     `json:"gender"`
	NIP       *string    `json:"nip,omitempty" maxLength:"18" pattern:"^[0-9]{18}$" nullable:"false"`
	NUPTK     *string    `json:"nuptk,omitempty" maxLength:"16" pattern:"^[0-9]{16}$" nullable:"false"`
	Positions []Position `json:"positions" maxItems:"10" doc:"Active positions in this unit."`
	Version   int32      `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (StaffSummary) SchemaDescription() string { return "A staff member as listed." }

type StaffSummaryPage struct {
	Items      []StaffSummary `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (StaffSummaryPage) SchemaDescription() string {
	return "Staff with an assignment in the unit, ordered by normalized name and ID."
}

type Staff struct {
	StaffSummary
	NIKMasked      *string           `json:"nikMasked,omitempty" maxLength:"16" pattern:"^\\*{12}[0-9]{4}$" nullable:"false"`
	IdentityStatus *IdentityStatus   `json:"identityStatus,omitempty" nullable:"false"`
	Email          *string           `json:"email,omitempty" format:"email" maxLength:"254" nullable:"false"`
	Phone          *string           `json:"phone,omitempty" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$" nullable:"false"`
	Assignments    []StaffAssignment `json:"assignments" maxItems:"50" doc:"Assignments in this unit only (BR-006)."`
}

func (Staff) SchemaDescription() string {
	return "A staff member's detail. Reading contact data is a sensitive read (FR-057)."
}

type StaffMatchRequest struct {
	NIK   server.PatchValue[string] `json:"nik,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	NIP   server.PatchValue[string] `json:"nip,omitzero" maxLength:"18" pattern:"^[0-9]{18}$"`
	NUPTK server.PatchValue[string] `json:"nuptk,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	Email server.PatchValue[string] `json:"email,omitzero" format:"email" maxLength:"254"`
}

func (StaffMatchRequest) SchemaDescription() string { return "Exactly one exact identifier." }

func (*StaffMatchRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.MinProperties, s.MaxProperties = new(1), new(1)
	return s
}

// Resolve mirrors the property bounds for the request decoder.
func (r *StaffMatchRequest) Resolve(_ huma.Context) []error {
	n := 0
	for _, v := range []*string{r.NIK.Value, r.NIP.Value, r.NUPTK.Value, r.Email.Value} {
		if v != nil {
			n++
		}
	}
	if n != 1 {
		return []error{&huma.ErrorDetail{Location: "body", Message: "Isi salah satu: NIK, NIP, NUPTK atau email"}}
	}
	return nil
}

type StaffMatch struct {
	MatchToken         string `json:"matchToken" minLength:"20" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" doc:"Valid 15 minutes for this subject and unit."`
	MaskedName         string `json:"maskedName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	AssignedInThisUnit bool   `json:"assignedInThisUnit"`
}

func (StaffMatch) SchemaDescription() string { return "One staff member of the foundation, masked." }

type CreateStaffAssignmentRequest struct {
	StaffID    server.PatchValue[value.ID] `json:"staffId,omitzero" format:"uuid" maxLength:"36"`
	MatchToken server.PatchValue[string]   `json:"matchToken,omitzero" minLength:"20" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	Position   Position                    `json:"position"`
	StartsOn   value.Date                  `json:"startsOn" format:"date" maxLength:"10"`
}

func (CreateStaffAssignmentRequest) SchemaDescription() string {
	return "A position for staff visible in this unit, or one found by a match token."
}

func (*CreateStaffAssignmentRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.OneOf = []*huma.Schema{selector(s, "staffId", "matchToken"), selector(s, "matchToken", "staffId")}
	return s
}

// Resolve mirrors oneOf for the request decoder.
func (r *CreateStaffAssignmentRequest) Resolve(_ huma.Context) []error {
	if (r.StaffID.Value == nil) == (r.MatchToken.Value == nil) {
		return []error{&huma.ErrorDetail{Location: "body", Message: "Pilih pegawai atau gunakan hasil pencarian"}}
	}
	return nil
}

type UpdateStaffAssignmentRequest struct {
	Position server.PatchValue[Position] `json:"position,omitzero"`
}

func (UpdateStaffAssignmentRequest) SchemaDescription() string {
	return "A new position for the assignment."
}

func (*UpdateStaffAssignmentRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return atLeastOne(s)
}

type EndStaffAssignmentRequest struct {
	EndsOn value.Date `json:"endsOn" format:"date" maxLength:"10"`
}

func (EndStaffAssignmentRequest) SchemaDescription() string { return "The last day of the assignment." }
