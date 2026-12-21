package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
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
	scope, ok := tenancy.From(ctx)
	subject, _ := tenancy.SubjectFrom(ctx)
	actor, err := value.ParseID(subject)
	if err != nil {
		return "", "", "", fmt.Errorf("identify logo owner: %w", err)
	}
	if !ok || !scope.Write || scope.Unit == (value.ID{}) || tenancy.IsConsole(ctx) {
		return "", "", "missing", nil
	}
	pending := "uploads/" + scope.Unit.String() + "/" + id.String()
	var expired bool
	var kind string
	var size int64
	err = tx.QueryRow(ctx, `SELECT expires_at<=clock_timestamp(),declared_type,declared_size FROM document.upload
 WHERE id=$1 AND unit_id=tenancy.current_unit() AND created_by=$2 AND purpose='unit_logo' AND object_key=$3 AND status='pending' FOR UPDATE`, id, actor, pending).Scan(&expired, &kind, &size)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", "missing", nil
	}
	if err != nil {
		return "", "", "", fmt.Errorf("lock logo: %w", err)
	}
	if expired {
		return "", "", "expired", nil
	}
	if c.Objects == nil {
		return "", "", "", domain.ErrUploadNotFound
	}
	data, reason := c.readLogo(ctx, pending, kind, size)
	if reason != "" {
		return "", "", reason, nil
	}
	key := "units/" + scope.Unit.String() + "/unit_logo/" + id.String()
	if err := c.Objects.Stage(ctx, tx, key, data); err != nil {
		return "", "", "", fmt.Errorf("stage logo: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE document.upload SET status='claimed',claimed_at=clock_timestamp() WHERE id=$1 AND status='pending' AND expires_at>clock_timestamp()`, id)
	if err != nil {
		return "", "", "", fmt.Errorf("claim logo: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return "", "", "expired", nil
	}
	return key, kind, "", nil
}

func (c Leases) readLogo(ctx context.Context, pending, kind string, size int64) ([]byte, string) {
	stream, err := c.Objects.Open(ctx, pending)
	if err != nil {
		return nil, "missing"
	}
	defer stream.Close()
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(stream, limit+1))
	if err != nil {
		return nil, "missing"
	}
	if len(data) > limit || size > limit {
		return nil, "too_large"
	}
	matches := kind == "image/png" && bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) || kind == "image/jpeg" && bytes.HasPrefix(data, []byte("\xff\xd8\xff"))
	if int64(len(data)) != size || !matches {
		return nil, "wrong_type"
	}
	return data, ""
}
