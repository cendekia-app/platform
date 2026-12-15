package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
)

type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}
type result[T any] struct{ Body T }

type createUploadInput struct {
	CreationHeaders
	Body CreateUploadRequest
}

type createConsoleUploadInput struct {
	CreationHeaders
	Body CreateConsoleUploadRequest
}

// RegisterContracts describes the new operations without enabling them.
func RegisterContracts(c app.Contracts) {
	app.Stub[createUploadInput, result[Upload]](c, "unit", "document.upload.create", huma.Operation{
		OperationID: "createUpload", Method: "POST", Path: "/uploads",
		Summary: "Create upload", Description: "Requires the claim permission for the purpose. Problems: upload-type-not-allowed, upload-too-large.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create upload."},
	})
	app.Stub[createConsoleUploadInput, result[Upload]](c, "console", "document.console_upload.create", huma.Operation{
		OperationID: "createConsoleUpload", Method: "POST", Path: "/console/uploads",
		Summary: "Create console upload", Description: "Requires console access to the target unit and the claim permission for the purpose. Problems: upload-type-not-allowed, upload-too-large.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create console upload."},
	})
}
