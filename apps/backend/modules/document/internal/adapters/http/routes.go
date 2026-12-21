package http

import (
	"context"
	"errors"
	"strconv"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"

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

type Issuer interface {
	Issue(context.Context, *value.ID, string, string, string, int32) (domain.Lease, error)
}

func problem(status int, kind, title string) error {
	return &app.ProblemDetails{Status: status, Type: "https://cendekia.app/problems/" + kind, Title: title}
}

// Name declaration errors even when the shared schema rejects a field.
func validate(purpose, kind string, size int32, console bool) []error {
	p, ok := domain.Purposes[purpose]
	if !ok || p.Console != console || size <= 0 {
		return nil
	}
	switch p.Check(kind, int64(size)) {
	case "too_large":
		return []error{problem(422, "upload-too-large", "Berkas terlalu besar")}
	case "wrong_type":
		return []error{problem(422, "upload-type-not-allowed", "Jenis berkas tidak diizinkan")}
	}
	return nil
}
func (in *createUploadInput) Resolve(_ huma.Context) []error {
	return validate(in.Body.Purpose, in.Body.ContentType, in.Body.SizeBytes, false)
}
func (in *createConsoleUploadInput) Resolve(_ huma.Context) []error {
	return validate(in.Body.Purpose, in.Body.ContentType, in.Body.SizeBytes, true)
}

func RegisterContracts(c app.Contracts, issuer Issuer) {
	app.Handle[createUploadInput, result[Upload]](c, "unit", "document.upload.create", huma.Operation{
		OperationID: "createUpload", Method: "POST", Path: "/uploads",
		Summary: "Create upload", Description: "Requires the claim permission for the purpose. Problems: upload-type-not-allowed, upload-too-large.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create upload."},
	}, func(ctx context.Context, in *createUploadInput) (*result[Upload], error) {
		return issue(ctx, issuer, nil, in.Key, in.Body.Purpose, in.Body.ContentType, in.Body.SizeBytes)
	})
	app.Handle[createConsoleUploadInput, result[Upload]](c, "console", "document.console_upload.create", huma.Operation{
		OperationID: "createConsoleUpload", Method: "POST", Path: "/console/uploads",
		Summary: "Create console upload", Description: "Requires console access to the target unit and the claim permission for the purpose. Problems: upload-type-not-allowed, upload-too-large.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create console upload."},
	}, func(ctx context.Context, in *createConsoleUploadInput) (*result[Upload], error) {
		return issue(tenancy.WithConsole(ctx), issuer, &in.Body.UnitID, in.Key, in.Body.Purpose, in.Body.ContentType, in.Body.SizeBytes)
	})
}
func issue(ctx context.Context, issuer Issuer, target *value.ID, key, purpose, kind string, size int32) (*result[Upload], error) {
	lease, err := issuer.Issue(ctx, target, key, purpose, kind, size)
	if errors.Is(err, authz.ErrForbidden) || errors.Is(err, access.ErrForbidden) {
		return nil, problem(403, "forbidden", "Anda tidak punya akses")
	}
	if errors.Is(err, domain.ErrRetry) {
		return nil, problem(409, "idempotency-conflict", "Kunci sudah dipakai untuk data lain.")
	}
	if err != nil {
		return nil, problem(503, "unavailable", "Layanan belum tersedia.")
	}
	return &result[Upload]{Body: Upload{ID: lease.ID, UploadURL: lease.URL, Method: "PUT", Headers: map[string]string{"Content-Type": kind, "Content-Length": strconv.Itoa(int(size))}, ExpiresAt: lease.ExpiresAt}}, nil
}
