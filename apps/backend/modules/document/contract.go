package document

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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

type StoredFile struct {
	Key         string
	ContentType string // from the content signature, not the client
	SizeBytes   int64
}

var (
	ErrUploadNotFound = errors.New("document: upload not found") // unknown, other unit, or already claimed
	ErrUploadInvalid  = errors.New("document: upload invalid")   // wrapped with the reason: too_large, wrong_type, missing, expired
)

type Service interface {
	PresignUpload(ctx context.Context, target *org.UnitID, purpose, contentType string, sizeBytes int64) (Upload, error)
	// ClaimUpload checks the stored object against the purpose's limits and makes it permanent, in tx.
	ClaimUpload(ctx context.Context, tx pgx.Tx, target *org.UnitID, upload value.ID, purpose string) (StoredFile, error)
	DownloadURL(ctx context.Context, key string) (string, error) // presigned, 15 minutes
	RenderPDF(ctx context.Context, template string, data any) ([]byte, error)
}
