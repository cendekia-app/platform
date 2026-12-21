package http

import (
	"context"
	"errors"
	"strconv"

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

// Resolve names logo errors even when the shared upload schema rejects
// the declaration before the handler runs (for example, image/gif).
func (in *createUploadInput) Resolve(_ huma.Context) []error {
	b := in.Body
	if b.Purpose != "unit_logo" {
		return nil
	}
	if b.SizeBytes > 1<<20 {
		return []error{&app.ProblemDetails{Status: 422, Type: "https://cendekia.app/problems/upload-too-large", Title: "Berkas terlalu besar"}}
	}
	if b.ContentType != "image/png" && b.ContentType != "image/jpeg" {
		return []error{&app.ProblemDetails{Status: 422, Type: "https://cendekia.app/problems/upload-type-not-allowed", Title: "Jenis berkas tidak diizinkan"}}
	}
	return nil
}

type createConsoleUploadInput struct {
	CreationHeaders
	Body CreateConsoleUploadRequest
}

type LogoIssuer interface {
	IssueLogo(context.Context, string, string, int32) (domain.Lease, error)
}

func RegisterContracts(c app.Contracts, roles access.Service, issuer LogoIssuer) {
	app.Handle[createUploadInput, result[Upload]](c, "unit", "document.upload.create", huma.Operation{
		OperationID: "createUpload", Method: "POST", Path: "/uploads",
		Summary: "Create upload", Description: "Requires the claim permission for the purpose. Problems: upload-type-not-allowed, upload-too-large.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create upload."},
	}, issueLogo(roles, issuer))
	app.Stub[createConsoleUploadInput, result[Upload]](c, "console", "document.console_upload.create", huma.Operation{
		OperationID: "createConsoleUpload", Method: "POST", Path: "/console/uploads",
		Summary: "Create console upload", Description: "Requires console access to the target unit and the claim permission for the purpose. Problems: upload-type-not-allowed, upload-too-large.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create console upload."},
	})
}
func issueLogo(roles access.Service, issuer LogoIssuer) func(context.Context, *createUploadInput) (*result[Upload], error) {
	return func(ctx context.Context, in *createUploadInput) (*result[Upload], error) {
		b := in.Body
		problem := func(status int, kind, title string) error {
			return &app.ProblemDetails{Status: status, Type: "https://cendekia.app/problems/" + kind, Title: title}
		}
		if b.Purpose != "unit_logo" {
			return nil, problem(501, "not-implemented", "Fitur ini belum tersedia")
		}
		if roles == nil {
			return nil, problem(503, "unavailable", "Layanan belum tersedia.")
		}
		if err := roles.Can(ctx, "org.unit.update", access.Target{}); err != nil {
			return nil, problem(403, "forbidden", "Anda tidak punya akses")
		}
		lease, err := issuer.IssueLogo(ctx, in.Key, b.ContentType, b.SizeBytes)
		if errors.Is(err, domain.ErrRetry) {
			return nil, problem(409, "idempotency-conflict", "Kunci sudah dipakai untuk data lain.")
		}
		if err != nil {
			return nil, problem(503, "unavailable", "Layanan belum tersedia.")
		}
		return &result[Upload]{Body: Upload{ID: lease.ID, UploadURL: lease.URL, Method: "PUT", Headers: map[string]string{"Content-Type": b.ContentType, "Content-Length": strconv.Itoa(int(b.SizeBytes))}, ExpiresAt: lease.ExpiresAt}}, nil
	}
}
