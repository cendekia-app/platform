package document

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// Upload describes the signed request for a temporary file.
type Upload struct {
	ID        value.ID
	UploadURL string
	Method    string
	Headers   map[string]string
	ExpiresAt time.Time
}

type StoredFile = domain.StoredFile

var (
	ErrUploadNotFound = domain.ErrUploadNotFound
	ErrUploadInvalid  = domain.ErrUploadInvalid
)

// EvidenceObjects reads pending uploads and stages the exact verified bytes.
// Stage must retain the pending object for retries and expose the permanent
// reference only through the committed upload row.
type EvidenceObjects interface {
	Open(context.Context, string) (io.ReadCloser, error)
	Stage(context.Context, pgx.Tx, string, []byte) error
}

type UploadClaimer interface {
	// ClaimUpload checks the stored object against the purpose's limits and makes it permanent, in tx.
	// It accepts only the uploader's own pending upload; the caller must have checked its operation's permission.
	ClaimUpload(ctx context.Context, tx pgx.Tx, target *org.UnitID, upload value.ID, purpose string) (StoredFile, error)
}

type UploadSigner interface {
	PresignUpload(ctx context.Context, target *org.UnitID, purpose, contentType string, sizeBytes int64) (Upload, error)
	DownloadURL(ctx context.Context, key string) (string, error) // presigned, 15 minutes
}

// LogoObjects signs PUTs bound to the declared media type, byte count and
// absolute expiry. DownloadURL signs a permanent key for 15 minutes.
type LogoObjects interface {
	OpenLogo(context.Context, string) (io.ReadCloser, error)
	EvidenceObjects
	SignUpload(ctx context.Context, key, kind string, size int32, until time.Time) (string, error)
	DownloadURL(ctx context.Context, key string) (string, error)
}

// PendingObjects removes temporary uploads. Deleting an absent key succeeds.
type PendingObjects interface {
	Delete(context.Context, string) error
}

// SignedReportPDF prints the savings reports with the two signature lines.
func SignedReportPDF(title string, rows []string) []byte { return domain.ReportPDF(title, rows, true) }

// RenderPDF selects an approved report layout. The caller supplies aggregate rows in display order.
func RenderPDF(ctx context.Context, template string, rows []string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("render document: %w", err)
	}
	if template != "client_report_monthly" {
		return nil, fmt.Errorf("unknown report template %q", template)
	}
	return domain.ReportPDF("Laporan bulanan uji coba", rows, false), nil
}
