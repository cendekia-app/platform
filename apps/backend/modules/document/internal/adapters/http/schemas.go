package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type CreateUploadRequest struct {
	Purpose     string `json:"purpose" enum:"unit_logo,importer.import,privacy.consent_form,finance.regional_check,billing.activation_evidence"`
	ContentType string `json:"contentType" enum:"image/png,image/jpeg,application/pdf,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,text/csv"`
	SizeBytes   int32  `json:"sizeBytes" format:"int32" minimum:"1" maximum:"5242880"`
}

func (CreateUploadRequest) SchemaDescription() string {
	return "Upload metadata for the current unit. The declared size is capped at 5 MiB."
}

type CreateConsoleUploadRequest struct {
	UnitID      value.ID `json:"unitId" format:"uuid" maxLength:"36"`
	Purpose     string   `json:"purpose" enum:"finance.regional_check,billing.activation_evidence"`
	ContentType string   `json:"contentType" enum:"image/png,image/jpeg,application/pdf"`
	SizeBytes   int32    `json:"sizeBytes" format:"int32" minimum:"1" maximum:"10485760"`
}

func (CreateConsoleUploadRequest) SchemaDescription() string {
	return "Evidence upload metadata for a named unit, up to 10 MiB."
}

type Upload struct {
	ID        value.ID          `json:"id" format:"uuid" maxLength:"36"`
	UploadURL string            `json:"uploadUrl" format:"uri" maxLength:"2000"`
	Method    string            `json:"method" enum:"PUT"`
	Headers   map[string]string `json:"headers" maxProperties:"5" doc:"Headers the client must send with the upload (Content-Type, Content-Length)."`
	ExpiresAt time.Time         `json:"expiresAt" format:"date-time"`
}

func (Upload) SchemaDescription() string {
	return "Temporary upload ID, signed URL and mandatory request headers."
}

func (*Upload) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.Properties["headers"].AdditionalProperties = &huma.Schema{Type: "string", MaxLength: new(200), Pattern: `^[^\x00-\x1f]*$`}
	return s
}
