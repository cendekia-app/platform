package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"
)

type Objects interface {
	Open(context.Context, string) (io.ReadCloser, error)
	Stage(context.Context, pgx.Tx, string, []byte) error
}
type Claims struct{ Objects Objects }

func (c Claims) ClaimUpload(ctx context.Context, tx pgx.Tx, unit *value.ID, id value.ID, purpose string) (domain.StoredFile, error) {
	var empty domain.StoredFile
	sub, _ := tenancy.SubjectFrom(ctx)
	actor, err := value.ParseID(sub)
	if err != nil || !tenancy.IsConsole(ctx) || unit == nil || purpose != "billing.activation_evidence" || c.Objects == nil {
		return empty, domain.ErrUploadNotFound
	}
	pending := "uploads/" + unit.String() + "/" + id.String()
	var size int64
	err = tx.QueryRow(ctx, `SELECT declared_size FROM document.upload
 WHERE id=$1 AND unit_id=$2 AND created_by=$3 AND purpose=$4 AND object_key=$5
 AND status='pending' AND declared_type='application/pdf' AND expires_at>clock_timestamp() FOR UPDATE`, id, *unit, actor, purpose, pending).Scan(&size)
	if errors.Is(err, pgx.ErrNoRows) {
		return empty, domain.ErrUploadNotFound
	}
	if err != nil {
		return empty, fmt.Errorf("lock pending upload: %w", err)
	}
	data, err := c.readPDF(ctx, pending, size)
	if err != nil {
		return empty, err
	}
	key := "units/" + unit.String() + "/" + purpose + "/" + id.String()
	if err := c.Objects.Stage(ctx, tx, key, data); err != nil {
		slog.ErrorContext(ctx, "stage upload failed", "error_class", fmt.Sprintf("%T", err), "upload_id", id.String())
		return empty, domain.ErrUploadInvalid
	}
	tag, err := tx.Exec(ctx, `UPDATE document.upload SET status='claimed',claimed_at=clock_timestamp()
 WHERE id=$1 AND status='pending' AND expires_at>clock_timestamp()`, id)
	if err != nil {
		return empty, fmt.Errorf("claim upload: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return empty, domain.ErrUploadInvalid
	}
	return domain.StoredFile{Key: key, ContentType: "application/pdf", SizeBytes: size}, nil
}

func (c Claims) readPDF(ctx context.Context, pending string, size int64) ([]byte, error) {
	if size < 5 || size > 10<<20 {
		return nil, domain.ErrUploadInvalid
	}
	stream, err := c.Objects.Open(ctx, pending)
	if err != nil {
		return nil, domain.ErrUploadNotFound
	}
	data, err := io.ReadAll(io.LimitReader(stream, size+1))
	if closeErr := stream.Close(); err != nil || closeErr != nil || int64(len(data)) != size || !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, domain.ErrUploadInvalid
	}
	return data, nil
}
