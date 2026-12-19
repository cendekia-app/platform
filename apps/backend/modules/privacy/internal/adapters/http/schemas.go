package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PrivacyNotice is one published version of a foundation's privacy notice.
type PrivacyNotice struct {
	ID            value.ID   `json:"id" format:"uuid" maxLength:"36"`
	FoundationID  value.ID   `json:"foundationId" format:"uuid" maxLength:"36"`
	Version       int32      `json:"version" minimum:"1" maximum:"100000"`
	EffectiveFrom value.Date `json:"effectiveFrom" format:"date" maxLength:"10"`
	Title         string     `json:"title" minLength:"3" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Body          string     `json:"body" minLength:"100" maxLength:"50000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Plain text; blank lines separate paragraphs."`
	PublishedAt   time.Time  `json:"publishedAt" format:"date-time"`
}

func (PrivacyNotice) SchemaDescription() string {
	return "One version of a foundation's privacy notice."
}

type PrivacyNoticeList struct {
	Items      []PrivacyNotice `json:"items" maxItems:"200"`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (PrivacyNoticeList) SchemaDescription() string { return "Privacy notices, newest version first." }

type PrivacyNoticeCreate struct {
	EffectiveFrom value.Date `json:"effectiveFrom" format:"date" maxLength:"10" doc:"Today or later."`
	Title         string     `json:"title" minLength:"3" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Body          string     `json:"body" minLength:"100" maxLength:"50000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

func (PrivacyNoticeCreate) SchemaDescription() string {
	return "A new privacy notice version to publish."
}

// ConsentPurpose is one reason the foundation asks guardians for consent.
type ConsentPurpose struct {
	ID          value.ID `json:"id" format:"uuid" maxLength:"36"`
	Code        string   `json:"code" maxLength:"41" pattern:"^[a-z][a-z0-9_]{2,40}$" example:"guardian_email"`
	Title       string   `json:"title" minLength:"3" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Description string   `json:"description" minLength:"10" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Active      bool     `json:"active"`
}

func (ConsentPurpose) SchemaDescription() string {
	return "A purpose guardians give or refuse consent for."
}

type ConsentPurposeList struct {
	Items      []ConsentPurpose `json:"items" maxItems:"200"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ConsentPurposeList) SchemaDescription() string { return "Consent purposes by code." }

type ConsentPurposeCreate struct {
	Code        string `json:"code" maxLength:"41" pattern:"^[a-z][a-z0-9_]{2,40}$"`
	Title       string `json:"title" minLength:"3" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Description string `json:"description" minLength:"10" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

func (ConsentPurposeCreate) SchemaDescription() string { return "A new consent purpose." }

// ConsentDecision is a guardian's recorded decision for one child and purpose.
type ConsentDecision struct {
	ID          value.ID   `json:"id" format:"uuid" maxLength:"36"`
	StudentID   value.ID   `json:"studentId" format:"uuid" maxLength:"36"`
	GuardianID  value.ID   `json:"guardianId" format:"uuid" maxLength:"36"`
	AuthorityID value.ID   `json:"authorityId" format:"uuid" maxLength:"36"`
	PurposeID   value.ID   `json:"purposeId" format:"uuid" maxLength:"36"`
	Decision    string     `json:"decision" enum:"given,refused,withdrawn"`
	NoticeID    value.ID   `json:"noticeId" format:"uuid" maxLength:"36"`
	Evidence    string     `json:"evidence" enum:"signed_form,witnessed_in_person"`
	UploadID    *value.ID  `json:"uploadId,omitempty" format:"uuid" maxLength:"36"`
	DecidedOn   value.Date `json:"decidedOn" format:"date" maxLength:"10"`
	RecordedAt  time.Time  `json:"recordedAt" format:"date-time"`
}

func (ConsentDecision) SchemaDescription() string {
	return "A guardian's consent decision for one child and purpose."
}

type ConsentDecisionList struct {
	Items      []ConsentDecision `json:"items" maxItems:"200"`
	NextCursor *string           `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ConsentDecisionList) SchemaDescription() string { return "Consent decisions, newest first." }

type ConsentDecisionCreate struct {
	StudentID   value.ID                    `json:"studentId" format:"uuid" maxLength:"36"`
	GuardianID  value.ID                    `json:"guardianId" format:"uuid" maxLength:"36"`
	AuthorityID value.ID                    `json:"authorityId" format:"uuid" maxLength:"36"`
	PurposeID   value.ID                    `json:"purposeId" format:"uuid" maxLength:"36"`
	Decision    string                      `json:"decision" enum:"given,refused,withdrawn"`
	NoticeID    value.ID                    `json:"noticeId" format:"uuid" maxLength:"36" doc:"Must be the version in effect on decidedOn."`
	Evidence    string                      `json:"evidence" enum:"signed_form,witnessed_in_person"`
	UploadID    server.PatchValue[value.ID] `json:"uploadId,omitzero" format:"uuid" maxLength:"36" doc:"Required when evidence is signed_form; JPEG or PNG up to 1 MiB."`
	DecidedOn   value.Date                  `json:"decidedOn" format:"date" maxLength:"10" doc:"Not in the future, at most 30 days ago."`
}

func (ConsentDecisionCreate) SchemaDescription() string { return "A consent decision to record." }

// DataSubjectRequest is a request under UU PDP tracked against its due time.
type DataSubjectRequest struct {
	ID                value.ID   `json:"id" format:"uuid" maxLength:"36"`
	SubjectType       string     `json:"subjectType" enum:"student,guardian,staff"`
	SubjectID         value.ID   `json:"subjectId" format:"uuid" maxLength:"36"`
	RequesterRelation string     `json:"requesterRelation" enum:"self,guardian_of_student,legal_representative"`
	Type              string     `json:"type" enum:"access,correction,deletion,restriction,portability,objection,other"`
	IdentityCheck     string     `json:"identityCheck" enum:"identity_card_seen,known_guardian_in_person,other"`
	Description       string     `json:"description,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	ReceivedAt        time.Time  `json:"receivedAt" format:"date-time"`
	DueAt             time.Time  `json:"dueAt" format:"date-time"`
	Status            string     `json:"status" enum:"received,in_progress,completed,refused"`
	Outcome           string     `json:"outcome,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	ClosedAt          *time.Time `json:"closedAt,omitempty" format:"date-time"`
	Version           int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

func (DataSubjectRequest) SchemaDescription() string {
	return "A data subject request and its due time."
}

type DataSubjectRequestList struct {
	Items      []DataSubjectRequest `json:"items" maxItems:"200"`
	NextCursor *string              `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (DataSubjectRequestList) SchemaDescription() string {
	return "Data subject requests, earliest due first."
}

type DataSubjectRequestCreate struct {
	SubjectType       string                    `json:"subjectType" enum:"student,guardian,staff"`
	SubjectID         value.ID                  `json:"subjectId" format:"uuid" maxLength:"36"`
	RequesterRelation string                    `json:"requesterRelation" enum:"self,guardian_of_student,legal_representative"`
	Type              string                    `json:"type" enum:"access,correction,deletion,restriction,portability,objection,other"`
	IdentityCheck     string                    `json:"identityCheck" enum:"identity_card_seen,known_guardian_in_person,other"`
	Description       server.PatchValue[string] `json:"description,omitzero" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	ReceivedAt        time.Time                 `json:"receivedAt" format:"date-time" maxLength:"35" doc:"Not in the future, at most 7 days ago."`
}

func (DataSubjectRequestCreate) SchemaDescription() string {
	return "A data subject request received in person."
}

type DataSubjectRequestTransition struct {
	Note string `json:"note" minLength:"3" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"The outcome on complete, the reason on refuse."`
}

func (DataSubjectRequestTransition) SchemaDescription() string {
	return "The note that closes a request."
}

// IncidentNotice is one required notice of a breach.
type IncidentNotice struct {
	ID          value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Recipient   string     `json:"recipient" enum:"foundation,data_subjects,authority,public"`
	DueAt       time.Time  `json:"dueAt" format:"date-time"`
	Status      string     `json:"status" enum:"pending,partial,sent"`
	SentAt      *time.Time `json:"sentAt,omitempty" format:"date-time"`
	Channel     string     `json:"channel,omitempty" enum:"email,letter,statutory_portal,public_notice"`
	EvidenceRef *value.ID  `json:"evidenceRef,omitempty" format:"uuid" maxLength:"36"`
}

func (IncidentNotice) SchemaDescription() string {
	return "One notice an incident requires, with its due time."
}

// Incident is a suspected or confirmed personal data breach. Summaries carry no personal data (BR-007).
type Incident struct {
	ID                   value.ID         `json:"id" format:"uuid" maxLength:"36"`
	FoundationID         value.ID         `json:"foundationId" format:"uuid" maxLength:"36"`
	UnitIDs              []value.ID       `json:"unitIds" minItems:"1" maxItems:"50"`
	DetectedAt           time.Time        `json:"detectedAt" format:"date-time"`
	Severity             string           `json:"severity" enum:"critical,major,minor"`
	Summary              string           `json:"summary" minLength:"10" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"No personal data."`
	ProcessorAwareAt     *time.Time       `json:"processorAwareAt,omitempty" format:"date-time" doc:"Cendekia awareness of a suspected breach."`
	ControllerAwareAt    *time.Time       `json:"controllerAwareAt,omitempty" format:"date-time" doc:"Controller awareness of a personal-data protection failure."`
	PublicNoticeRequired bool             `json:"publicNoticeRequired,omitempty"`
	AffectedSubjectCount *int32           `json:"affectedSubjectCount,omitempty" minimum:"0" maximum:"10000000"`
	Status               string           `json:"status" enum:"open,contained,closed"`
	Notices              []IncidentNotice `json:"notices" maxItems:"20"`
	Version              int32            `json:"version" minimum:"1" maximum:"2147483647"`
}

func (Incident) SchemaDescription() string { return "A personal data breach and its required notices." }

func (Incident) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return uuidItems(s, "unitIds")
}

type IncidentList struct {
	Items      []Incident `json:"items" maxItems:"200"`
	NextCursor *string    `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (IncidentList) SchemaDescription() string { return "Incidents, newest detection first." }

type IncidentCreate struct {
	FoundationID         value.ID                     `json:"foundationId" format:"uuid" maxLength:"36"`
	UnitIDs              []value.ID                   `json:"unitIds" minItems:"1" maxItems:"50" uniqueItems:"true"`
	DetectedAt           time.Time                    `json:"detectedAt" format:"date-time" maxLength:"35"`
	Severity             string                       `json:"severity" enum:"critical,major,minor"`
	Summary              string                       `json:"summary" minLength:"10" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	ProcessorAwareAt     server.PatchValue[time.Time] `json:"processorAwareAt,omitzero" format:"date-time" maxLength:"35" doc:"Cendekia awareness of a suspected breach."`
	ControllerAwareAt    server.PatchValue[time.Time] `json:"controllerAwareAt,omitzero" format:"date-time" maxLength:"35" doc:"Controller awareness of a personal-data protection failure."`
	PublicNoticeRequired server.PatchValue[bool]      `json:"publicNoticeRequired,omitzero"`
	AffectedSubjectCount server.PatchValue[int32]     `json:"affectedSubjectCount,omitzero" minimum:"0" maximum:"10000000"`
}

func (IncidentCreate) SchemaDescription() string { return "A newly detected incident." }

func (IncidentCreate) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return uuidItems(s, "unitIds")
}

type IncidentUpdate struct {
	Severity             server.PatchValue[string]    `json:"severity,omitzero" enum:"critical,major,minor"`
	Summary              server.PatchValue[string]    `json:"summary,omitzero" minLength:"10" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	ProcessorAwareAt     server.PatchValue[time.Time] `json:"processorAwareAt,omitzero" format:"date-time" maxLength:"35" doc:"Cendekia awareness of a suspected breach."`
	ControllerAwareAt    server.PatchValue[time.Time] `json:"controllerAwareAt,omitzero" format:"date-time" maxLength:"35" doc:"Controller awareness of a personal-data protection failure."`
	PublicNoticeRequired server.PatchValue[bool]      `json:"publicNoticeRequired,omitzero"`
	AffectedSubjectCount server.PatchValue[int32]     `json:"affectedSubjectCount,omitzero" minimum:"0" maximum:"10000000"`
	Status               server.PatchValue[string]    `json:"status,omitzero" enum:"contained,closed"`
}

func (IncidentUpdate) SchemaDescription() string {
	return "Changes to an incident; at least one field."
}

func (IncidentUpdate) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	one := 1
	s.MinProperties = &one
	return s
}

type IncidentNoticeCreate struct {
	Recipient string `json:"recipient" enum:"public"`
}

func (IncidentNoticeCreate) SchemaDescription() string {
	return "An extra notice beyond the required ones."
}

type IncidentNoticeSend struct {
	Channel                 string    `json:"channel" enum:"email,letter,statutory_portal,public_notice"`
	SentAt                  time.Time `json:"sentAt" format:"date-time" maxLength:"35"`
	ExposureCategories      string    `json:"exposureCategories" minLength:"1" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	ExposureTimingAndMethod string    `json:"exposureTimingAndMethod" minLength:"1" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	MitigationAndRecovery   string    `json:"mitigationAndRecovery" minLength:"1" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	EvidenceRef             value.ID  `json:"evidenceRef" format:"uuid" maxLength:"36" doc:"Restricted written dispatch and receipt manifest."`
	Complete                bool      `json:"complete" doc:"Every required recipient for this notice has dispatch evidence."`
}

func (IncidentNoticeSend) SchemaDescription() string { return "Proof that a notice was sent." }

var uuidLength = 36

// uuidItems documents the items of an ID list as UUIDs; Huma does not carry field tags onto slice items.
func uuidItems(s *huma.Schema, field string) *huma.Schema {
	if ids, ok := s.Properties[field]; ok && ids.Items != nil {
		ids.Items.Format = "uuid"
		ids.Items.MaxLength = &uuidLength
	}
	return s
}
