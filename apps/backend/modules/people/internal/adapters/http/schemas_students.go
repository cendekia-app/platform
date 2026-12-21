package http

import (
	"regexp"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// StudentStatus is where a student stands in the unit.
type StudentStatus string

func (StudentStatus) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Enum: []any{"active", "transferred_out", "graduated", "withdrawn"},
		Description: "Only active students can change (BR-003)."}
}

type Gender string

func (Gender) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Enum: []any{"male", "female"}}
}

type WithdrawalReason string

func (WithdrawalReason) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Enum: []any{"moved_away", "dropped_out", "deceased", "other"}}
}

type StudentIdentityCheck struct {
	Kind      string     `json:"kind" enum:"nisn,nik,origin_npsn"`
	Source    string     `json:"source" enum:"nisn_reference,verval_pd,dukcapil_civil_record,education_registry"`
	CheckedOn value.Date `json:"checkedOn" format:"date" maxLength:"10"`
	Result    string     `json:"result" enum:"confirmed,conflict"`
}

func (StudentIdentityCheck) SchemaDescription() string {
	return "An operator's independent check of one identifier against its official source (FR-071)."
}

type IdentityStatus struct {
	NISN string `json:"nisn" enum:"pending,verified"`
	NIK  string `json:"nik" enum:"pending,verified"`
}

func (IdentityStatus) SchemaDescription() string {
	return "Whether each national identifier has been verified. Shown to authorised operators only."
}

type Admission struct {
	Kind             string                    `json:"kind" enum:"new,transfer_in"`
	OriginSchoolName server.PatchValue[string] `json:"originSchoolName,omitzero" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]*$" doc:"Required for transfer_in."`
	OriginNPSN       server.PatchValue[string] `json:"originNpsn,omitzero" maxLength:"8" pattern:"^[0-9A-Z]{8}$"`
}

func (Admission) SchemaDescription() string { return "How the student joined the unit." }

// schoolNamePattern accepts a name with no control character and at least one
// character that is not Unicode white space (the set strings.TrimSpace
// removes, U+0085 and U+3000 included). The ASCII and Latin-1 code points use
// \xHH escapes and the rest are literal characters, so Go and ECMAScript read
// the pattern the same way.
const schoolNamePattern = `^[^\x00-\x1f\x7f]*[^\x00-\x20\x7f\x85\xa0` +
	"\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000" + `][^\x00-\x1f\x7f]*$`

var schoolName = regexp.MustCompile(schoolNamePattern)

// TransformSchema publishes the conditional requirement as one closed branch
// per kind: a transfer names a nonblank origin school.
func (*Admission) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	fresh := without(s)
	fresh.Properties["kind"] = &huma.Schema{Type: huma.TypeString, Enum: []any{"new"}}
	fresh.Required = []string{"kind"}
	transfer := without(s)
	transfer.Properties["kind"] = &huma.Schema{Type: huma.TypeString, Enum: []any{"transfer_in"}}
	transfer.Properties["originSchoolName"] = &huma.Schema{Type: huma.TypeString, MinLength: new(1), MaxLength: new(200), Pattern: schoolNamePattern}
	transfer.Required = []string{"kind", "originSchoolName"}
	s.OneOf = []*huma.Schema{fresh, transfer}
	return s
}

// Resolve mirrors the conditional requirement for the request decoder.
func (a *Admission) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	if a.Kind == "transfer_in" && (a.OriginSchoolName.Value == nil || !schoolName.MatchString(*a.OriginSchoolName.Value)) {
		return []error{&huma.ErrorDetail{Location: path.With("originSchoolName"), Message: "Isi nama sekolah asal"}}
	}
	return nil
}

type CreateStudentRequest struct {
	FullName                     string                                    `json:"fullName" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Gender                       Gender                                    `json:"gender"`
	BirthDate                    value.Date                                `json:"birthDate" format:"date" maxLength:"10"`
	BirthPlace                   server.PatchValue[string]                 `json:"birthPlace,omitzero" maxLength:"100" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	NIS                          server.PatchValue[string]                 `json:"nis,omitzero" minLength:"1" maxLength:"20" pattern:"^[0-9A-Za-z./-]+$"`
	NISN                         server.PatchValue[string]                 `json:"nisn,omitzero" maxLength:"10" pattern:"^[0-9]{10}$"`
	NIK                          server.PatchValue[string]                 `json:"nik,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	IdentityChecks               server.PatchValue[[]StudentIdentityCheck] `json:"identityChecks,omitzero" maxItems:"3"`
	Address                      server.PatchValue[string]                 `json:"address,omitzero" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b-\\x1f\\x7f]*$"`
	Admission                    Admission                                 `json:"admission"`
	AcknowledgePossibleDuplicate server.PatchValue[bool]                   `json:"acknowledgePossibleDuplicate,omitzero" doc:"Create the record although it may duplicate an existing one. Omitted means false."`
}

func (CreateStudentRequest) SchemaDescription() string {
	return "A new active student. NIS is numbered by the unit when omitted and auto-numbering is on."
}

// UpdateStudentRequest changes an active student. A null optional field clears it.
type UpdateStudentRequest struct {
	FullName       server.PatchValue[string]                 `json:"fullName,omitzero" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Gender         server.PatchValue[Gender]                 `json:"gender,omitzero"`
	BirthDate      server.PatchValue[value.Date]             `json:"birthDate,omitzero" format:"date" maxLength:"10"`
	BirthPlace     server.Clearable[string]                  `json:"birthPlace,omitzero" maxLength:"100" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	NIS            server.Clearable[string]                  `json:"nis,omitzero" minLength:"1" maxLength:"20" pattern:"^[0-9A-Za-z./-]+$"`
	NISN           server.Clearable[string]                  `json:"nisn,omitzero" maxLength:"10" pattern:"^[0-9]{10}$"`
	NIK            server.Clearable[string]                  `json:"nik,omitzero" maxLength:"16" pattern:"^[0-9]{16}$"`
	IdentityChecks server.PatchValue[[]StudentIdentityCheck] `json:"identityChecks,omitzero" maxItems:"3"`
	Address        server.Clearable[string]                  `json:"address,omitzero" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b-\\x1f\\x7f]*$"`
}

func (UpdateStudentRequest) SchemaDescription() string {
	return "Changes to an active student. A null optional field clears it."
}

func (*UpdateStudentRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return atLeastOne(s)
}

type StudentSummary struct {
	ID       value.ID      `json:"id" format:"uuid" maxLength:"36"`
	FullName string        `json:"fullName" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Gender   Gender        `json:"gender"`
	NIS      *string       `json:"nis,omitempty" maxLength:"20" pattern:"^[0-9A-Za-z./-]+$" nullable:"false"`
	NISN     *string       `json:"nisn,omitempty" maxLength:"10" pattern:"^[0-9]{10}$" nullable:"false"`
	Status   StudentStatus `json:"status"`
	Version  int32         `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (StudentSummary) SchemaDescription() string { return "A student as listed." }

type StudentSummaryPage struct {
	Items      []StudentSummary `json:"items" maxItems:"200"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (StudentSummaryPage) SchemaDescription() string {
	return "Students of the unit ordered by normalized name and ID."
}

type Student struct {
	StudentSummary
	BirthDate             value.Date      `json:"birthDate" format:"date" maxLength:"10"`
	BirthPlace            *string         `json:"birthPlace,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f\\x7f]*$" nullable:"false"`
	NIKMasked             *string         `json:"nikMasked,omitempty" maxLength:"16" pattern:"^\\*{12}[0-9]{4}$" nullable:"false"`
	IdentityStatus        *IdentityStatus `json:"identityStatus,omitempty" nullable:"false"`
	Address               *string         `json:"address,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b-\\x1f\\x7f]*$" nullable:"false"`
	StatusSince           value.Date      `json:"statusSince" format:"date" maxLength:"10"`
	OriginSchoolName      *string         `json:"originSchoolName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]*$" nullable:"false"`
	OriginNPSN            *string         `json:"originNpsn,omitempty" maxLength:"8" pattern:"^[0-9A-Z]{8}$" nullable:"false"`
	TransferredFromUnitID *value.ID       `json:"transferredFromUnitId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	CreatedAt             time.Time       `json:"createdAt" format:"date-time"`
}

func (Student) SchemaDescription() string {
	return "A student's detail. Reading it is a sensitive read (FR-057); the NIK is masked."
}

type StudentNIK struct {
	NIK string `json:"nik" maxLength:"16" pattern:"^[0-9]{16}$"`
}

func (StudentNIK) SchemaDescription() string { return "The full NIK. Each reveal is audited." }

type StatusEntry struct {
	ID                    value.ID          `json:"id" format:"uuid" maxLength:"36"`
	Event                 string            `json:"event" enum:"registered,transferred_in,transferred_out,graduated,withdrawn,reinstated"`
	FromStatus            *StudentStatus    `json:"fromStatus,omitempty" nullable:"false"`
	ToStatus              StudentStatus     `json:"toStatus"`
	EffectiveOn           value.Date        `json:"effectiveOn" format:"date" maxLength:"10"`
	WithdrawalReason      *WithdrawalReason `json:"withdrawalReason,omitempty" nullable:"false"`
	DestinationUnitID     *value.ID         `json:"destinationUnitId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	DestinationSchoolName *string           `json:"destinationSchoolName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]*$" nullable:"false"`
	Note                  *string           `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]*$" nullable:"false"`
	ReversesEntryID       *value.ID         `json:"reversesEntryId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	CreatedAt             time.Time         `json:"createdAt" format:"date-time"`
}

func (StatusEntry) SchemaDescription() string { return "One append-only change of a student's status." }

type StatusEntryPage struct {
	Items      []StatusEntry `json:"items" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (StatusEntryPage) SchemaDescription() string {
	return "Status history, newest effective date first, then newest entry."
}

type TransferDestination struct {
	Kind       string                      `json:"kind" enum:"within_foundation,other_school"`
	UnitID     server.PatchValue[value.ID] `json:"unitId,omitzero" format:"uuid" maxLength:"36"`
	SchoolName server.PatchValue[string]   `json:"schoolName,omitzero" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	NPSN       server.PatchValue[string]   `json:"npsn,omitzero" maxLength:"8" pattern:"^[0-9A-Z]{8}$"`
}

func (TransferDestination) SchemaDescription() string {
	return "Another unit of the same foundation, or a school outside it."
}

// TransformSchema publishes the destination as a oneOf of two closed
// objects, one per kind, so client validators reject fields of the other kind.
func (*TransferDestination) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return &huma.Schema{Type: huma.TypeObject, OneOf: []*huma.Schema{
		destination(s, "within_foundation", []string{"unitId"}),
		destination(s, "other_school", []string{"schoolName"}, "npsn"),
	}}
}

// destination is one kind's closed branch, built from the parent's property
// schemas: the kind, its required fields and its optional ones.
func destination(parent *huma.Schema, kind string, required []string, optional ...string) *huma.Schema {
	s := &huma.Schema{
		Type: huma.TypeObject, AdditionalProperties: false,
		Properties: map[string]*huma.Schema{"kind": {Type: huma.TypeString, Enum: []any{kind}}},
		Required:   append([]string{"kind"}, required...),
	}
	for _, name := range append(required, optional...) {
		s.Properties[name] = parent.Properties[name]
	}
	return s
}

// Resolve mirrors oneOf for the request decoder.
func (d *TransferDestination) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	switch {
	case d.Kind == "within_foundation" && (d.UnitID.Value == nil || d.SchoolName.Value != nil || d.NPSN.Value != nil):
		return []error{&huma.ErrorDetail{Location: path.String(), Message: "Pilih unit tujuan di yayasan ini"}}
	case d.Kind == "other_school" && (d.SchoolName.Value == nil || d.UnitID.Value != nil):
		return []error{&huma.ErrorDetail{Location: path.String(), Message: "Isi nama sekolah tujuan"}}
	}
	return nil
}

type TransferOutRequest struct {
	EffectiveOn value.Date                `json:"effectiveOn" format:"date" maxLength:"10"`
	Destination TransferDestination       `json:"destination"`
	Note        server.PatchValue[string] `json:"note,omitzero" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
}

func (TransferOutRequest) SchemaDescription() string { return "Where and when the student leaves." }

type GraduateRequest struct {
	EffectiveOn value.Date `json:"effectiveOn" format:"date" maxLength:"10"`
}

func (GraduateRequest) SchemaDescription() string { return "Graduation date." }

type WithdrawRequest struct {
	EffectiveOn value.Date                `json:"effectiveOn" format:"date" maxLength:"10"`
	Reason      WithdrawalReason          `json:"reason"`
	Note        server.PatchValue[string] `json:"note,omitzero" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
}

func (WithdrawRequest) SchemaDescription() string { return "Withdrawal date and reason." }

type ReinstateRequest struct {
	Reason string `json:"reason" minLength:"10" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
}

func (ReinstateRequest) SchemaDescription() string {
	return "Why the principal reverses the last status change."
}

// TransferUnit is a unit of the same foundation a student can move to or come from.
type TransferUnit struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
}

func (TransferUnit) SchemaDescription() string {
	return "Another unit of the same foundation, by name only."
}

type TransferUnitPage struct {
	Items []TransferUnit `json:"items" maxItems:"200"`
}

func (TransferUnitPage) SchemaDescription() string { return "Units ordered by name and ID." }

// IncomingTransferSummary is a transfer offer as the list shows it, without
// the student's birth date.
type IncomingTransferSummary struct {
	ID                value.ID   `json:"id" format:"uuid" maxLength:"36"`
	SourceUnitID      value.ID   `json:"sourceUnitId" format:"uuid" maxLength:"36"`
	Status            string     `json:"status" enum:"pending,accepted,declined,expired,cancelled"`
	EffectiveOn       value.Date `json:"effectiveOn" format:"date" maxLength:"10"`
	StudentName       *string    `json:"studentName,omitempty" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$" nullable:"false" doc:"Present while pending."`
	StudentNISN       *string    `json:"studentNisn,omitempty" maxLength:"10" pattern:"^[0-9]{10}$" nullable:"false"`
	GuardianCount     *int32     `json:"guardianCount,omitempty" format:"int32" minimum:"0" maximum:"20" nullable:"false"`
	AcceptedStudentID *value.ID  `json:"acceptedStudentId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ExpiresAt         time.Time  `json:"expiresAt" format:"date-time"`
	CreatedAt         time.Time  `json:"createdAt" format:"date-time"`
	Version           int32      `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (IncomingTransferSummary) SchemaDescription() string {
	return "A transfer offer in the list. Open the offer to see the student's birth date."
}

// IncomingTransfer is one offer with the full snapshot.
type IncomingTransfer struct {
	IncomingTransferSummary
	StudentBirthDate *string `json:"studentBirthDate,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Present while pending."`
}

func (IncomingTransfer) SchemaDescription() string {
	return "A transfer offer from another unit of the foundation. The snapshot is deleted once decided."
}

type IncomingTransferPage struct {
	Items      []IncomingTransferSummary `json:"items" maxItems:"200"`
	NextCursor *string                   `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (IncomingTransferPage) SchemaDescription() string { return "Transfer offers, newest first." }

type AcceptTransferRequest struct {
	EffectiveOn value.Date                `json:"effectiveOn" format:"date" maxLength:"10"`
	NIS         server.PatchValue[string] `json:"nis,omitzero" minLength:"1" maxLength:"20" pattern:"^[0-9A-Za-z./-]+$"`
}

func (AcceptTransferRequest) SchemaDescription() string {
	return "Arrival date and optional NIS in this unit."
}

type ReasonRequest struct {
	Reason string `json:"reason" minLength:"3" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
}

func (ReasonRequest) SchemaDescription() string { return "Why the record is declined or ended." }

// Resolve names identifier failures even when schema validation runs before the handler.
// Huma supplies the individual field locations for pattern violations.
func (b *CreateStudentRequest) Resolve(_ huma.Context) []error {
	for _, field := range []struct {
		input    *string
		location string
		check    func(string, string) (string, *domain.FieldError)
	}{
		{b.NIS.Value, "body.nis", domain.NIS},
		{b.NISN.Value, "body.nisn", domain.NISN},
		{b.NIK.Value, "body.nik", domain.NIK},
		{b.Admission.OriginNPSN.Value, "body.admission.originNpsn", domain.NPSN},
	} {
		if field.input != nil {
			if _, err := field.check(*field.input, field.location); err != nil {
				return []error{studentError(err)}
			}
		}
	}
	return nil
}
