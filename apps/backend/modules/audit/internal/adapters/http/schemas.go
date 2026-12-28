package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// AuditChange is one field of an audited write. Secret fields carry no values.
type AuditChange struct {
	Field  string `json:"field" minLength:"1" maxLength:"100" pattern:"^[a-zA-Z][a-zA-Z0-9_.\\[\\]]*$" example:"endsOn"`
	Secret bool   `json:"secret" doc:"True means the value is never stored; old and new are absent."`
	Old    any    `json:"old,omitempty" doc:"JSON value before; absent on create."`
	New    any    `json:"new,omitempty" doc:"JSON value after; absent on archive or removal."`
}

func (AuditChange) SchemaDescription() string {
	return "One changed field. Personal and unlisted fields keep only their name."
}

// AuditEntry is one entry of a unit's or the platform's hash chain.
type AuditEntry struct {
	ID           value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Seq          int64         `json:"seq" minimum:"1" maximum:"9007199254740991"`
	OccurredAt   time.Time     `json:"occurredAt" format:"date-time"`
	ActorKind    string        `json:"actorKind" enum:"staff,console,system,guardian_pin,guardian,student"`
	ActorSubject string        `json:"actorSubject,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	ActorName    string        `json:"actorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Resolved at read time, not stored."`
	Role         string        `json:"role,omitempty" maxLength:"80" pattern:"^[a-z_,]+$" doc:"The role that allowed it. Several own roles that allow it together are separated by commas."`
	SourceIP     string        `json:"sourceIp,omitempty" maxLength:"45" pattern:"^[0-9A-Fa-f:.]*$"`
	UserAgent    string        `json:"userAgent,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Action       string        `json:"action" maxLength:"100" pattern:"^[a-z][a-z0-9_]*(\\.[a-z][a-z0-9_]*){2}$" example:"finance.deposit.create"`
	TargetType   string        `json:"targetType" maxLength:"60" pattern:"^[a-z][a-z0-9_]*\\.[a-z][a-z0-9_]*$" example:"finance.deposit"`
	TargetID     *value.ID     `json:"targetId,omitempty" format:"uuid" maxLength:"36"`
	Changes      []AuditChange `json:"changes" maxItems:"200"`
	Note         string        `json:"note,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	UnitID       *value.ID     `json:"unitId,omitempty" format:"uuid" maxLength:"36" doc:"Console lists only."`
	Hash         string        `json:"hash" maxLength:"64" pattern:"^[0-9a-f]{64}$"`
}

func (AuditEntry) SchemaDescription() string {
	return "One audited write: who, from where, what changed and the entry's chain hash."
}

type AuditEntryList struct {
	Items      []AuditEntry `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (AuditEntryList) SchemaDescription() string { return "Audit entries, newest sequence first." }

// SensitiveRead is one logged read of a child's sensitive data.
type SensitiveRead struct {
	ID           value.ID   `json:"id" format:"uuid" maxLength:"36"`
	OccurredAt   time.Time  `json:"occurredAt" format:"date-time"`
	ActorKind    string     `json:"actorKind" enum:"staff,console,system,guardian_pin,guardian,student"`
	ActorSubject string     `json:"actorSubject,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	ActorName    string     `json:"actorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Role         string     `json:"role,omitempty" maxLength:"80" pattern:"^[a-z_,]+$" doc:"The role that allowed it. Several own roles that allow it together are separated by commas."`
	SourceIP     string     `json:"sourceIp,omitempty" maxLength:"45" pattern:"^[0-9A-Fa-f:.]*$"`
	Operation    string     `json:"operation" maxLength:"80" pattern:"^[a-z][A-Za-z0-9]*$" example:"getStudent"`
	Purpose      string     `json:"purpose" enum:"view,export,print,support"`
	TargetType   string     `json:"targetType" maxLength:"60" pattern:"^[a-z][a-z0-9_]*\\.[a-z][a-z0-9_]*$"`
	TargetCount  int32      `json:"targetCount" minimum:"0" maximum:"1000000"`
	TargetIDs    []value.ID `json:"targetIds,omitempty" maxItems:"200"`
}

func (SensitiveRead) SchemaDescription() string {
	return "One logged read of a child's sensitive data."
}

// TransformSchema documents each target ID as a UUID; Huma does not carry
// field tags onto slice items.
func (SensitiveRead) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	if ids, ok := s.Properties["targetIds"]; ok && ids.Items != nil {
		ids.Items.Format = "uuid"
		ids.Items.MaxLength = &uuidLength
	}
	return s
}

var uuidLength = 36

type SensitiveReadList struct {
	Items      []SensitiveRead `json:"items" maxItems:"200"`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (SensitiveReadList) SchemaDescription() string { return "Sensitive reads, newest first." }

type AuditExportCreate struct {
	From         value.Date `json:"from" format:"date" maxLength:"10"`
	To           value.Date `json:"to" format:"date" maxLength:"10" doc:"Inclusive; at most 366 days after from."`
	Action       string     `json:"action,omitempty" maxLength:"100" pattern:"^[a-z][a-z0-9_.]*$"`
	ActorSubject string     `json:"actorSubject,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
}

func (AuditExportCreate) SchemaDescription() string {
	return "The period and filters of an audit export."
}

type AuditExport struct {
	ID        value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Status    string    `json:"status" enum:"queued,running,succeeded,failed"`
	Progress  int32     `json:"progress" minimum:"0" maximum:"100"`
	ResultURL string    `json:"resultUrl,omitempty" format:"uri" maxLength:"2000" doc:"Present when succeeded; expires after 15 minutes."`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
}

func (AuditExport) SchemaDescription() string {
	return "An audit export job and, when done, its download link."
}

type ChainBreak struct {
	ID         value.ID    `json:"id" format:"uuid" maxLength:"36"`
	UnitID     value.ID    `json:"unitId" format:"uuid" maxLength:"36" doc:"The nil UUID for the platform chain."`
	Kind       string      `json:"kind" enum:"hash_mismatch,sequence_gap,digest_missing,digest_mismatch"`
	Seq        int64       `json:"seq,omitempty" minimum:"1" maximum:"9007199254740991"`
	Day        *value.Date `json:"day,omitempty" format:"date" maxLength:"10"`
	DetectedAt time.Time   `json:"detectedAt" format:"date-time"`
	Resolved   bool        `json:"resolved"`
}

func (ChainBreak) SchemaDescription() string {
	return "A break the nightly verification found in a chain."
}

type ChainBreakList struct {
	Items      []ChainBreak `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ChainBreakList) SchemaDescription() string { return "Chain breaks, newest first." }

type ChainStatus struct {
	EntryCount     int64        `json:"entryCount" minimum:"0" maximum:"9007199254740991"`
	LastVerifiedAt *time.Time   `json:"lastVerifiedAt,omitempty" format:"date-time"`
	LastDigestDay  *value.Date  `json:"lastDigestDay,omitempty" format:"date" maxLength:"10"`
	Breaks         []ChainBreak `json:"breaks" maxItems:"20" doc:"Unresolved only, newest 20."`
}

func (ChainStatus) SchemaDescription() string {
	return "Whether the unit's chain is intact and when it was last checked."
}
