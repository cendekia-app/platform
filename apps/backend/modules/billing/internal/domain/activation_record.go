package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type CreateActivationRecordRequest struct {
	UnitID                 value.ID   `json:"unitId" format:"uuid" maxLength:"36"`
	ActivatedOn            value.Date `json:"activatedOn" format:"date" maxLength:"10" doc:"Within seven days of today in Jakarta."`
	SignedDocumentUploadID value.ID   `json:"signedDocumentUploadId" format:"uuid" maxLength:"36"`
	OverrideReason         string     `json:"overrideReason,omitempty" minLength:"20" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	Supersedes             *value.ID  `json:"supersedes,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	SupersedeReason        string     `json:"supersedeReason,omitempty" minLength:"20" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

type ActivationRecord struct {
	CreateActivationRecordRequest
	ActivationFacts
}

type ActivationFacts struct {
	ID                     value.ID  `json:"id" format:"uuid" maxLength:"36"`
	FoundationID           value.ID  `json:"foundationId" format:"uuid" maxLength:"36"`
	StudentsSubmitted      int32     `json:"studentsSubmitted" minimum:"1" maximum:"2147483647"`
	StudentsRecorded       int32     `json:"studentsRecorded" minimum:"0" maximum:"2147483647"`
	ClassGroupsSubmitted   int32     `json:"classGroupsSubmitted" minimum:"1" maximum:"2147483647"`
	ClassGroupsRecorded    int32     `json:"classGroupsRecorded" minimum:"0" maximum:"2147483647"`
	StudentCompleteness    int32     `json:"studentCompleteness" minimum:"0" maximum:"10000"`
	ClassGroupCompleteness int32     `json:"classGroupCompleteness" minimum:"0" maximum:"10000"`
	RegionalCheckID        value.ID  `json:"regionalCheckId" format:"uuid" maxLength:"36"`
	DeploymentEvidenceID   value.ID  `json:"deploymentEvidenceId" format:"uuid" maxLength:"36"`
	RecordedBy             value.ID  `json:"recordedBy" format:"uuid" maxLength:"36"`
	CreatedAt              time.Time `json:"createdAt" format:"date-time" maxLength:"35"`
}

// ActivationSummary deliberately excludes free-text reasons from history.
type ActivationSummary struct {
	ActivationFacts
	UnitID                 value.ID   `json:"unitId" format:"uuid" maxLength:"36"`
	ActivatedOn            value.Date `json:"activatedOn" format:"date" maxLength:"10" doc:"Within seven days of today in Jakarta."`
	SignedDocumentUploadID value.ID   `json:"signedDocumentUploadId" format:"uuid" maxLength:"36"`
	Supersedes             *value.ID  `json:"supersedes,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
}
type ActivationRecordPage struct {
	Items      []ActivationSummary `json:"items" maxItems:"200"`
	NextCursor string              `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$"`
}
