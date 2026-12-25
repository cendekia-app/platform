package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

type UnitIdentifierCheck struct {
	Namespace        string     `json:"namespace" enum:"npsn,nsm"`
	EvidenceRef      value.ID   `json:"evidenceRef" format:"uuid" maxLength:"36"`
	CheckedOn        value.Date `json:"checkedOn" format:"date" maxLength:"10"`
	RegistryUnitType string     `json:"registryUnitType" minLength:"1" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
}

func (UnitIdentifierCheck) SchemaDescription() string {
	return "Evidence of a national school number check against its issuing registry."
}

// Address is the address wire format.
type Address struct {
	Street     string `json:"street" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	Village    string `json:"village" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"100" doc:"Desa or kelurahan."`
	District   string `json:"district" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"100" doc:"Kecamatan."`
	Regency    string `json:"regency" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"100" doc:"Kabupaten or kota."`
	Province   string `json:"province" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"100"`
	PostalCode string `json:"postalCode" maxLength:"5" pattern:"^[0-9]{5}$"`
}

func (Address) SchemaDescription() string { return "Postal address used on the unit letterhead." }

type Foundation struct {
	ID        value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Name      string    `json:"name" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	Version   int32     `json:"version" maximum:"2147483647" format:"int32" minimum:"1"`
}

func (Foundation) SchemaDescription() string { return "Foundation managed by console staff." }

type FoundationPage struct {
	Items      []Foundation `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (FoundationPage) SchemaDescription() string { return "Foundations ordered by name and ID." }

type CreateFoundationRequest struct {
	Name string `json:"name" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
}

func (CreateFoundationRequest) SchemaDescription() string { return "Name of the new foundation." }

type UpdateNameRequest struct {
	Name server.PatchValue[string] `json:"name,omitzero" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
}

func (UpdateNameRequest) SchemaDescription() string {
	return "New name for an existing foundation or institution."
}

func (*UpdateNameRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.MinProperties = new(1)
	return s
}

type Institution struct {
	ID           value.ID  `json:"id" format:"uuid" maxLength:"36"`
	FoundationID value.ID  `json:"foundationId" format:"uuid" maxLength:"36"`
	Name         string    `json:"name" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	CreatedAt    time.Time `json:"createdAt" format:"date-time"`
	Version      int32     `json:"version" maximum:"2147483647" format:"int32" minimum:"1"`
}

func (Institution) SchemaDescription() string { return "An institution belonging to a foundation." }

type InstitutionPage struct {
	Items      []Institution `json:"items" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (InstitutionPage) SchemaDescription() string {
	return "Institutions of one foundation ordered by name and ID."
}

type CreateInstitutionRequest struct {
	FoundationID value.ID `json:"foundationId" format:"uuid" maxLength:"36"`
	Name         string   `json:"name" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
}

func (CreateInstitutionRequest) SchemaDescription() string {
	return "A new institution and its parent foundation."
}

// UnitSummary is the unit summary wire format.
type UnitSummary struct {
	ID            value.ID  `json:"id" format:"uuid" maxLength:"36"`
	InstitutionID value.ID  `json:"institutionId" format:"uuid" maxLength:"36"`
	FoundationID  value.ID  `json:"foundationId" format:"uuid" maxLength:"36"`
	Name          string    `json:"name" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	Level         UnitLevel `json:"level"`
	NPSN          *string   `json:"npsn,omitempty" pattern:"^[0-9A-Z]{8}$" minLength:"8" maxLength:"8" nullable:"false"`
	NSM           *string   `json:"nsm,omitempty" pattern:"^[0-9]{12}$" minLength:"12" maxLength:"12" nullable:"false"`
	TimeZone      string    `json:"timeZone" enum:"Asia/Jakarta,Asia/Makassar,Asia/Jayapura" doc:"WIB, WITA, WIT. Used to display instants."`
	Version       int32     `json:"version" maximum:"2147483647" format:"int32" minimum:"1"`
}

func (UnitSummary) SchemaDescription() string {
	return "Unit identity, parent IDs, display time zone and version."
}

type UnitSummaryPage struct {
	Items      []UnitSummary `json:"items" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (UnitSummaryPage) SchemaDescription() string {
	return "Visible units by level order, name and ID."
}

// CreateUnitRequest is the create unit request wire format.
type CreateUnitRequest struct {
	IdentifierChecks []UnitIdentifierCheck     `json:"identifierChecks,omitempty" minItems:"1" maxItems:"2"`
	InstitutionID    value.ID                  `json:"institutionId" format:"uuid" maxLength:"36"`
	Name             string                    `json:"name" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	Level            UnitLevel                 `json:"level"`
	NPSN             server.PatchValue[string] `json:"npsn,omitzero" pattern:"^[0-9A-Z]{8}$" minLength:"8" maxLength:"8"`
	NSM              server.PatchValue[string] `json:"nsm,omitzero" pattern:"^[0-9]{12}$" minLength:"12" maxLength:"12"`
	TimeZone         server.PatchValue[string] `json:"timeZone,omitzero" enum:"Asia/Jakarta,Asia/Makassar,Asia/Jayapura" doc:"WIB, WITA, WIT. Used to display instants. Asia/Jakarta when omitted."`
}

func (CreateUnitRequest) SchemaDescription() string {
	return "A school with at least one national number, or an office without any."
}

func (*CreateUnitRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.AnyOf = []*huma.Schema{{Required: []string{"npsn"}}, {Required: []string{"nsm"}}, {Properties: map[string]*huma.Schema{"level": {Type: "string", Enum: []any{domain.Office}}}, Required: []string{"level"}}}
	s.Properties["timeZone"].Default = "Asia/Jakarta"
	return s
}

// UpdateUnitIdentityRequest Level is not accepted (BR-004). Removing the last school number is refused (BR-003).
type UpdateUnitIdentityRequest struct {
	IdentifierChecks server.PatchValue[[]UnitIdentifierCheck] `json:"identifierChecks,omitzero" minItems:"1" maxItems:"2"`
	Name             server.PatchValue[string]                `json:"name,omitzero" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	NPSN             server.Clearable[string]                 `json:"npsn,omitzero" pattern:"^[0-9A-Z]{8}$" minLength:"8" maxLength:"8"`
	NSM              server.Clearable[string]                 `json:"nsm,omitzero" pattern:"^[0-9]{12}$" minLength:"12" maxLength:"12"`
}

func (UpdateUnitIdentityRequest) SchemaDescription() string {
	return "Identity changes exclude level. A null number clears that identifier."
}

func (*UpdateUnitIdentityRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.MinProperties = new(1)
	return s
}

type MoveUnitRequest struct {
	InstitutionID value.ID `json:"institutionId" format:"uuid" maxLength:"36"`
}

func (MoveUnitRequest) SchemaDescription() string {
	return "Destination institution within the same foundation."
}

type MyUnit struct {
	Unit           UnitSummary `json:"unit"`
	FoundationName string      `json:"foundationName" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	Roles          []string    `json:"roles" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,console_staff" minItems:"1" maxItems:"9"`
	ReadOnly       bool        `json:"readOnly"`
}

func (MyUnit) SchemaDescription() string {
	return "A unit available to the signed-in account and its granted roles."
}

type MyUnitPage struct {
	Items      []MyUnit `json:"items" maxItems:"200"`
	NextCursor *string  `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (MyUnitPage) SchemaDescription() string {
	return "Memberships ordered by foundation, level, unit name and ID."
}

// UnitProfile is the unit profile wire format.
type UnitProfile struct {
	Unit              UnitSummary `json:"unit"`
	FoundationName    string      `json:"foundationName" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	Address           *Address    `json:"address,omitempty"`
	Phone             *string     `json:"phone,omitempty" pattern:"^\\+62[1-9][0-9]{7,11}$" maxLength:"15" doc:"Stored in international form." nullable:"false"`
	Email             *string     `json:"email,omitempty" format:"email" maxLength:"254" nullable:"false"`
	Website           *website    `json:"website,omitempty" nullable:"false"`
	LetterheadTagline *string     `json:"letterheadTagline,omitempty" pattern:"^[^\\x00-\\x1f]*$" maxLength:"200" doc:"One optional line under the unit name, e.g. accreditation." nullable:"false"`
	LogoURL           *string     `json:"logoUrl,omitempty" format:"uri" maxLength:"2000" doc:"Presigned download URL, valid 15 minutes." nullable:"false"`
	TimeZone          string      `json:"timeZone" enum:"Asia/Jakarta,Asia/Makassar,Asia/Jayapura" doc:"WIB, WITA, WIT. Used to display instants."`
	Version           int32       `json:"version" maximum:"2147483647" format:"int32" minimum:"1"`
}

func (UnitProfile) SchemaDescription() string {
	return "Current profile and letterhead settings for the selected unit."
}

// UpdateUnitProfileRequest Fields set to null are cleared.
type UpdateUnitProfileRequest struct {
	Address           server.Clearable[Address]  `json:"address,omitzero"`
	Phone             server.Clearable[string]   `json:"phone,omitzero" pattern:"^\\+62[1-9][0-9]{7,11}$" maxLength:"15" doc:"Stored in international form."`
	Email             server.Clearable[string]   `json:"email,omitzero" format:"email" maxLength:"254"`
	Website           server.Clearable[website]  `json:"website,omitzero"`
	LetterheadTagline server.Clearable[string]   `json:"letterheadTagline,omitzero" pattern:"^[^\\x00-\\x1f]*$" maxLength:"200"`
	LogoUploadID      server.Clearable[value.ID] `json:"logoUploadId,omitzero" format:"uuid" maxLength:"36"`
	TimeZone          server.PatchValue[string]  `json:"timeZone,omitzero" enum:"Asia/Jakarta,Asia/Makassar,Asia/Jayapura" doc:"WIB, WITA, WIT. Used to display instants."`
}

func (UpdateUnitProfileRequest) SchemaDescription() string {
	return "Profile changes only. Null clears an optional field."
}

func (*UpdateUnitProfileRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.MinProperties = new(1)
	return s
}

type OfficialIdentifier struct {
	Kind  string `json:"kind" enum:"nip,nuptk,niy"`
	Value string `json:"value" pattern:"^[0-9A-Za-z.-]+$" minLength:"1" maxLength:"30"`
}

func (OfficialIdentifier) SchemaDescription() string {
	return "Restricted signatory identifier, omitted from routine documents."
}

type OfficialAppointment struct {
	ID            value.ID            `json:"id" format:"uuid" maxLength:"36"`
	Position      string              `json:"position" enum:"principal,treasurer"`
	Name          string              `json:"name" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	StaffID       *value.ID           `json:"staffId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Identifier    *OfficialIdentifier `json:"identifier,omitempty"`
	EffectiveFrom value.Date          `json:"effectiveFrom" format:"date" maxLength:"10"`
	EffectiveTo   *value.Date         `json:"effectiveTo,omitempty" format:"date" maxLength:"10" doc:"Derived; the day before the next appointment of the same position. Absent while open." nullable:"false"`
	Status        string              `json:"status" enum:"active,cancelled"`
	CreatedAt     time.Time           `json:"createdAt" format:"date-time"`
	Version       int32               `json:"version" maximum:"2147483647" format:"int32" minimum:"1"`
}

func (OfficialAppointment) SchemaDescription() string {
	return "An appointment with its effective period and cancellation status."
}

type OfficialAppointmentPage struct {
	Items      []OfficialAppointment `json:"items" maxItems:"200"`
	NextCursor *string               `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (OfficialAppointmentPage) SchemaDescription() string {
	return "Appointments by position, descending effective date and ID."
}

type CreateOfficialAppointmentRequest struct {
	IdentifierEvidenceRef server.PatchValue[value.ID]           `json:"identifierEvidenceRef,omitzero" format:"uuid" maxLength:"36"`
	Position              string                                `json:"position" enum:"principal,treasurer"`
	Name                  string                                `json:"name" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	StaffID               server.PatchValue[value.ID]           `json:"staffId,omitzero" format:"uuid" maxLength:"36" doc:"A staff record of the current unit (spec 0007)."`
	Identifier            server.PatchValue[OfficialIdentifier] `json:"identifier,omitzero"`
	EffectiveFrom         value.Date                            `json:"effectiveFrom" format:"date" maxLength:"10"`
}

func (CreateOfficialAppointmentRequest) SchemaDescription() string {
	return "A new appointment and its effective date."
}

// TransformSchema keeps the identifier a reference, as in the response; the
// server.PatchValue wrapper would otherwise inline it.
func (*CreateOfficialAppointmentRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.Properties["identifier"] = &huma.Schema{Ref: "#/components/schemas/OfficialIdentifier"}
	return s
}

type UpdateOfficialAppointmentRequest struct {
	IdentifierEvidenceRef server.PatchValue[value.ID]          `json:"identifierEvidenceRef,omitzero" format:"uuid" maxLength:"36"`
	Name                  server.PatchValue[string]            `json:"name,omitzero" pattern:"^[^\\x00-\\x1f]*$" minLength:"1" maxLength:"200"`
	Identifier            server.Clearable[OfficialIdentifier] `json:"identifier,omitzero"`
	EffectiveFrom         server.PatchValue[value.Date]        `json:"effectiveFrom,omitzero" format:"date" maxLength:"10" doc:"Accepted only while the appointment is in the future."`
}

func (UpdateOfficialAppointmentRequest) SchemaDescription() string {
	return "Changes to an appointment. Only future appointments may change date."
}

func (*UpdateOfficialAppointmentRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.MinProperties = new(1)
	return s
}

// Resolve mirrors anyOf for the request decoder, which does not enforce
// required-only subschemas. A school can supply both identifiers, an office none.
func (r *CreateUnitRequest) Resolve(_ huma.Context) []error {
	if r.Level != domain.Office && r.NPSN.Value == nil && r.NSM.Value == nil {
		return []error{&huma.ErrorDetail{Location: "body", Message: "Isi NPSN atau NSM"}}
	}
	return nil
}
