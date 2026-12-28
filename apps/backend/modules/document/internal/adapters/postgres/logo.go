package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"
)

func (c Leases) DownloadURL(ctx context.Context, key string) (string, error) {
	if c.Objects == nil {
		return "", domain.ErrUploadNotFound
	}
	return c.Objects.DownloadURL(ctx, key)
}
func (c Leases) ClaimLogo(ctx context.Context, tx pgx.Tx, id value.ID) (string, string, string, error) {
	if c.Objects == nil {
		return "", "", "", domain.ErrUploadNotFound
	}
	file, err := (Claims{Objects: c.Objects, Pool: c.Pool, Console: c.Console}).ClaimUpload(ctx, tx, nil, id, "unit_logo")
	var invalid domain.Invalid
	if errors.As(err, &invalid) {
		return "", "", invalid.Reason, nil
	}
	if errors.Is(err, domain.ErrUploadNotFound) {
		return "", "", "missing", nil
	}
	return file.Key, file.ContentType, "", err
}
