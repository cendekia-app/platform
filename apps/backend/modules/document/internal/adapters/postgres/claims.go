package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"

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

func owner(ctx context.Context, target *value.ID, purpose string) (value.ID, value.ID, error) {
	var unit value.ID
	subject, _ := tenancy.SubjectFrom(ctx)
	actor, err := value.ParseID(subject)
	p, ok := domain.Purposes[purpose]
	if !ok || err != nil || p.Console != tenancy.IsConsole(ctx) || p.Console != (target != nil) {
		return unit, actor, domain.ErrUploadNotFound
	}
	if target != nil {
		unit = *target
	} else {
		scope, ok := tenancy.From(ctx)
		if !ok || !scope.Write || scope.Subject != subject {
			return unit, actor, domain.ErrUploadNotFound
		}
		unit = scope.Unit
	}
	if unit == (value.ID{}) {
		return unit, actor, domain.ErrUploadNotFound
	}
	return unit, actor, nil
}

func (c Claims) ClaimUpload(ctx context.Context, tx pgx.Tx, target *value.ID, id value.ID, purpose string) (domain.StoredFile, error) {
	var empty domain.StoredFile
	unit, actor, err := owner(ctx, target, purpose)
	if err != nil || c.Objects == nil {
		return empty, domain.ErrUploadNotFound
	}
	pending := "uploads/" + unit.String() + "/" + id.String()
	var size int64
	var kind string
	var expired bool
	err = tx.QueryRow(ctx, `SELECT declared_type,declared_size,expires_at<=clock_timestamp() FROM document.upload
 WHERE id=$1 AND unit_id=coalesce($2::uuid,tenancy.current_unit()) AND created_by=$3 AND purpose=$4 AND object_key=$5
 AND status='pending' FOR UPDATE`, id, target, actor, purpose, pending).Scan(&kind, &size, &expired)
	if errors.Is(err, pgx.ErrNoRows) {
		return empty, domain.ErrUploadNotFound
	}
	if err != nil {
		return empty, fmt.Errorf("lock pending upload: %w", err)
	}
	if expired {
		return empty, domain.Invalid{Reason: "expired"}
	}
	data, err := c.verifiedBytes(ctx, pending, purpose, kind, size)
	if err != nil {
		return empty, err
	}
	key := "units/" + unit.String() + "/" + purpose + "/" + id.String()
	if err := c.Objects.Stage(ctx, tx, key, data); err != nil {
		return empty, domain.ErrUploadInvalid
	}
	tag, err := tx.Exec(ctx, `UPDATE document.upload SET status='claimed',claimed_at=clock_timestamp() WHERE id=$1 AND status='pending' AND expires_at>clock_timestamp()`, id)
	if err != nil {
		return empty, fmt.Errorf("claim upload: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return empty, domain.Invalid{Reason: "expired"}
	}
	return domain.StoredFile{Key: key, ContentType: kind, SizeBytes: size}, nil
}

func (c Claims) verifiedBytes(ctx context.Context, pending, purpose, kind string, size int64) ([]byte, error) {
	p := domain.Purposes[purpose]
	if reason := p.Check(kind, size); reason != "" {
		return nil, domain.Invalid{Reason: reason}
	}
	stream, err := c.Objects.Open(ctx, pending)
	if err != nil {
		return nil, domain.Invalid{Reason: "missing"}
	}
	data, err := io.ReadAll(io.LimitReader(stream, p.Limit+1))
	if closeErr := stream.Close(); err != nil || closeErr != nil {
		return nil, domain.Invalid{Reason: "missing"}
	}
	if int64(len(data)) > p.Limit {
		return nil, domain.Invalid{Reason: "too_large"}
	}
	if int64(len(data)) != size || !domain.Matches(kind, data) {
		return nil, domain.Invalid{Reason: "wrong_type"}
	}
	return data, nil
}
