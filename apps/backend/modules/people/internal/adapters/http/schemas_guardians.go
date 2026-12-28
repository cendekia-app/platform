package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Relationship string

func (Relationship) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Enum: []any{"father", "mother", "guardian", "other"},
		Description: "A label only. It proves no legal authority (FR-072)."}
}

type PINStatus string

func (PINStatus) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Enum: []any{"not_set", "active", "locked"}}
}

type FirstLink struct {
	StudentID    value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	Relationship Relationship `json:"relationship"`
	IsPrimary    bool         `json:"isPrimary"`
}

func (FirstLink) SchemaDescription() string { return "The student the new guardian is linked to." }

type CreateGuardianRequest struct {
	FullName                     string                    `json:"fullName" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	NIK                          server.PatchValue[string] `json:"nik,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	Phone                        server.PatchValue[string] `json:"phone,omitzero" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$"`
	Email                        server.PatchValue[string] `json:"email,omitzero" format:"email" maxLength:"254"`
	Link                         FirstLink                 `json:"link"`
	AcknowledgePossibleDuplicate server.PatchValue[bool]   `json:"acknowledgePossibleDuplicate,omitzero" doc:"Create the record although it may duplicate an existing one. Omitted means false."`
}

func (CreateGuardianRequest) SchemaDescription() string {
	return "A guardian of the foundation and their first link in this unit."
}

// UpdateGuardianRequest changes a guardian for every unit. A null optional field clears it.
type UpdateGuardianRequest struct {
	FullName server.PatchValue[string] `json:"fullName,omitzero" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	NIK      server.Clearable[string]  `json:"nik,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	Phone    server.Clearable[string]  `json:"phone,omitzero" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$"`
	Email    server.Clearable[string]  `json:"email,omitzero" format:"email" maxLength:"254"`
}

func (UpdateGuardianRequest) SchemaDescription() string {
	return "Changes to a guardian, saved once for every unit."
}

func (*UpdateGuardianRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return atLeastOne(s)
}

type GuardianSummary struct {
	ID                 value.ID  `json:"id" format:"uuid" maxLength:"36"`
	FullName           string    `json:"fullName" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	LinkedStudentCount int32     `json:"linkedStudentCount" format:"int32" minimum:"0" maximum:"2147483647" doc:"Active links in this unit."`
	PINStatus          PINStatus `json:"pinStatus"`
	Version            int32     `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (GuardianSummary) SchemaDescription() string { return "A guardian as listed." }

type GuardianSummaryPage struct {
	Items      []GuardianSummary `json:"items" maxItems:"200"`
	NextCursor *string           `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (GuardianSummaryPage) SchemaDescription() string {
	return "Guardians with an active link in the unit, ordered by normalized name and ID."
}

type GuardianLink struct {
	ID                 value.ID     `json:"id" format:"uuid" maxLength:"36"`
	GuardianID         value.ID     `json:"guardianId" format:"uuid" maxLength:"36"`
	GuardianName       *string      `json:"guardianName,omitempty" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$" nullable:"false"`
	StudentID          value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName        *string      `json:"studentName,omitempty" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$" nullable:"false"`
	Relationship       Relationship `json:"relationship"`
	IsPrimary          bool         `json:"isPrimary"`
	StartedAt          time.Time    `json:"startedAt" format:"date-time"`
	EndedAt            *time.Time   `json:"endedAt,omitempty" format:"date-time" nullable:"false"`
	AuthorityStatus    *string      `json:"authorityStatus,omitempty" enum:"unverified,verified,expired,revoked" nullable:"false" doc:"Authorised operators only."`
	AuthorityID        *value.ID    `json:"authorityId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Authorised operators only."`
	AuthorityDocument  *string      `json:"authorityDocument,omitempty" enum:"birth_certificate,family_card,court_order" nullable:"false" doc:"The original an operator saw. Authorised operators only."`
	AuthorityCheckedAt *time.Time   `json:"authorityCheckedAt,omitempty" format:"date-time" nullable:"false" doc:"Authorised operators only."`
	AuthorityUntil     *value.Date  `json:"authorityUntil,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Exclusive end date. Authorised operators only."`
	Version            int32        `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (GuardianLink) SchemaDescription() string { return "A guardian's link to a student of this unit." }

type GuardianLinkPage struct {
	Items      []GuardianLink `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (GuardianLinkPage) SchemaDescription() string {
	return "A student's guardian links, primary first, then oldest first."
}

type Guardian struct {
	GuardianSummary
	NIKMasked      *string         `json:"nikMasked,omitempty" maxLength:"16" pattern:"^\\*{12}[0-9]{4}$" nullable:"false"`
	IdentityStatus *IdentityStatus `json:"identityStatus,omitempty" nullable:"false"`
	Phone          *string         `json:"phone,omitempty" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$" nullable:"false"`
	Email          *string         `json:"email,omitempty" format:"email" maxLength:"254" nullable:"false"`
	PINLockedUntil *time.Time      `json:"pinLockedUntil,omitempty" format:"date-time" nullable:"false"`
	Links          []GuardianLink  `json:"links" maxItems:"20" doc:"Links to students of this unit only (BR-006)."`
}

func (Guardian) SchemaDescription() string {
	return "A guardian's detail. Reading contact data is a sensitive read (FR-057)."
}

type GuardianMatchRequest struct {
	NIK   server.PatchValue[string] `json:"nik,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	Phone server.PatchValue[string] `json:"phone,omitzero" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$"`
}

func (GuardianMatchRequest) SchemaDescription() string { return "Exactly one exact identifier." }

func (*GuardianMatchRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.MinProperties, s.MaxProperties = new(1), new(1)
	return s
}

// Resolve mirrors the property bounds for the request decoder.
func (r *GuardianMatchRequest) Resolve(_ huma.Context) []error {
	if (r.NIK.Value == nil) == (r.Phone.Value == nil) {
		return []error{&huma.ErrorDetail{Location: "body", Message: "Isi salah satu: NIK atau nomor HP"}}
	}
	return nil
}

type GuardianMatch struct {
	MatchToken       string    `json:"matchToken" minLength:"20" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" doc:"Valid 15 minutes for this subject, unit and guardian."`
	MaskedName       string    `json:"maskedName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$" example:"S***i W*****o"`
	LinkedInThisUnit bool      `json:"linkedInThisUnit"`
	GuardianID       *value.ID `json:"guardianId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Only when linkedInThisUnit."`
}

func (GuardianMatch) SchemaDescription() string { return "One guardian of the foundation, masked." }

type GuardianMatchList struct {
	Items []GuardianMatch `json:"items" minItems:"1" maxItems:"5"`
}

func (GuardianMatchList) SchemaDescription() string { return "Up to five matching guardians." }

type LinkGuardianRequest struct {
	GuardianID   server.PatchValue[value.ID] `json:"guardianId,omitzero" format:"uuid" maxLength:"36"`
	MatchToken   server.PatchValue[string]   `json:"matchToken,omitzero" minLength:"20" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	Relationship Relationship                `json:"relationship"`
	IsPrimary    bool                        `json:"isPrimary"`
}

func (LinkGuardianRequest) SchemaDescription() string {
	return "A guardian visible in this unit, or one found by a match token."
}

func (*LinkGuardianRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.OneOf = []*huma.Schema{selector(s, "guardianId", "matchToken"), selector(s, "matchToken", "guardianId")}
	return s
}

// Resolve mirrors oneOf for the request decoder.
func (r *LinkGuardianRequest) Resolve(_ huma.Context) []error {
	if (r.GuardianID.Value == nil) == (r.MatchToken.Value == nil) {
		return []error{&huma.ErrorDetail{Location: "body", Message: "Pilih wali atau gunakan hasil pencarian"}}
	}
	return nil
}

type GuardianAuthority struct {
	Basis       string                        `json:"basis" enum:"parental_authority,legal_guardianship"`
	EvidenceRef server.PatchValue[value.ID]   `json:"evidenceRef,omitzero" format:"uuid" maxLength:"36" doc:"Restricted reference to unit-held evidence."`
	Document    server.PatchValue[string]     `json:"document,omitzero" enum:"birth_certificate,family_card,court_order" doc:"The original the operator saw. A guardianship needs the court's order."`
	SeenOn      server.PatchValue[value.Date] `json:"seenOn,omitzero" format:"date" maxLength:"10" doc:"The day the operator saw it."`
	ValidFrom   value.Date                    `json:"validFrom" format:"date" maxLength:"10"`
	ValidUntil  server.PatchValue[string]     `json:"validUntil,omitzero" format:"date" maxLength:"10" doc:"Exclusive end date."`
}

func (GuardianAuthority) SchemaDescription() string {
	return "A verified basis for a guardian's legal authority over the child (FR-072), resting on held evidence or on an original the operator saw."
}

// TransformSchema publishes the two kinds of proof as closed branches.
func (*GuardianAuthority) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	seen := selector(s, "document", "evidenceRef")
	seen.Required = append(seen.Required, "seenOn")
	s.OneOf = []*huma.Schema{seen, selector(s, "evidenceRef", "document", "seenOn")}
	return s
}

// proven mirrors those branches for the request decoder.
func (a *GuardianAuthority) proven() bool {
	return (a.EvidenceRef.Value != nil) != (a.Document.Value != nil) && (a.Document.Value != nil) == (a.SeenOn.Value != nil)
}

type UpdateGuardianLinkRequest struct {
	Relationship    server.PatchValue[Relationship]      `json:"relationship,omitzero"`
	IsPrimary       server.PatchValue[bool]              `json:"isPrimary,omitzero"`
	Authority       server.PatchValue[GuardianAuthority] `json:"authority,omitzero"`
	RevokeAuthority server.PatchValue[bool]              `json:"revokeAuthority,omitzero" enum:"true"`
}

func (UpdateGuardianLinkRequest) SchemaDescription() string {
	return "Changes to a link. Authority and its revocation are mutually exclusive."
}

// TransformSchema publishes the exclusion as three closed branches (grant,
// revoke, neither) rather than not, which client generators drop.
func (*UpdateGuardianLinkRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.OneOf = []*huma.Schema{
		selector(s, "authority", "revokeAuthority"),
		selector(s, "revokeAuthority", "authority"),
		without(s, "authority", "revokeAuthority"),
	}
	return atLeastOne(s)
}

// Resolve mirrors the exclusion for the request decoder.
func (r *UpdateGuardianLinkRequest) Resolve(_ huma.Context) []error {
	if r.Authority.Value != nil && r.RevokeAuthority.Value != nil {
		return []error{&huma.ErrorDetail{Location: "body", Message: "Pilih tetapkan atau cabut kewenangan, bukan keduanya"}}
	}
	if a := r.Authority.Value; a != nil && !a.proven() {
		return []error{&huma.ErrorDetail{Location: "body.authority", Message: "Pilih dokumen dan isi tanggal melihatnya"}}
	}
	return nil
}

type SetPINRequest struct {
	PIN             string `json:"pin" maxLength:"6" pattern:"^[0-9]{6}$" writeOnly:"true"`
	PINConfirmation string `json:"pinConfirmation" maxLength:"6" pattern:"^[0-9]{6}$" writeOnly:"true"`
}

func (SetPINRequest) SchemaDescription() string {
	return "The guardian types the same six digits twice. Staff never see it (BR-007)."
}

type ResetPINRequest struct {
	SetPINRequest
	IdentityCheck string `json:"identityCheck" enum:"ktp,kk,known_in_person"`
}

func (ResetPINRequest) SchemaDescription() string {
	return "A new PIN after the operator checks the guardian's identity in person."
}

type PINState struct {
	GuardianID value.ID   `json:"guardianId" format:"uuid" maxLength:"36"`
	PINStatus  PINStatus  `json:"pinStatus"`
	SetAt      *time.Time `json:"setAt,omitempty" format:"date-time" nullable:"false"`
}

func (PINState) SchemaDescription() string { return "Whether a guardian has a PIN. Never the PIN." }
