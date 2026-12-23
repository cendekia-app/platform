package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"
)

type Objects interface {
	Open(context.Context, string) (io.ReadCloser, error)
	Stage(context.Context, pgx.Tx, string, []byte) error
}

type Claims struct {
	Objects Objects
	Pool    *pgxpool.Pool
	Console db.ConsolePool
}

func uploadLockKey(unit, id value.ID) string {
	return "document.upload:" + unit.String() + ":" + id.String()
}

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

type uploadMeta struct {
	kind string
	size int64
}

func (c Claims) readPending(ctx context.Context, tx pgx.Tx, target *value.ID, id, actor value.ID, purpose, pending string, lock bool) (uploadMeta, error) {
	query := `SELECT declared_type,declared_size,expires_at<=clock_timestamp() FROM document.upload
 WHERE id=$1 AND unit_id=coalesce($2::uuid,tenancy.current_unit()) AND created_by=$3 AND purpose=$4 AND object_key=$5
 AND status='pending'`
	if lock {
		query += " FOR NO KEY UPDATE"
	}
	var m uploadMeta
	var expired bool
	err := tx.QueryRow(ctx, query, id, target, actor, purpose, pending).Scan(&m.kind, &m.size, &expired)
	if errors.Is(err, pgx.ErrNoRows) {
		return m, domain.ErrUploadNotFound
	}
	if err != nil {
		return m, fmt.Errorf("read pending upload: %w", err)
	}
	if expired {
		return m, domain.Invalid{Reason: "expired"}
	}
	return m, nil
}

func (c Claims) markClaimed(ctx context.Context, tx pgx.Tx, target *value.ID, id, actor, attemptID value.ID, purpose, pending string) error {
	tag, err := tx.Exec(ctx, `UPDATE document.upload SET status='claimed',claimed_at=clock_timestamp()
 WHERE id=$1 AND unit_id=coalesce($2::uuid,tenancy.current_unit()) AND created_by=$3 AND purpose=$4 AND object_key=$5
 AND status='pending' AND expires_at>clock_timestamp()`, id, target, actor, purpose, pending)
	if err != nil {
		return fmt.Errorf("claim upload: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return domain.Invalid{Reason: "expired"}
	}
	tag, err = tx.Exec(ctx, `UPDATE document.staged_object SET state='committed',committed_at=clock_timestamp()
 WHERE id=$1 AND state='staging'`, attemptID)
	if err != nil {
		return fmt.Errorf("commit staged object: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return errors.New("staged object not marked committed")
	}
	return nil
}

func (c Claims) ClaimUpload(ctx context.Context, tx pgx.Tx, target *value.ID, id value.ID, purpose string) (domain.StoredFile, error) {
	var empty domain.StoredFile
	unit, actor, err := owner(ctx, target, purpose)
	if err != nil || c.Objects == nil {
		return empty, domain.ErrUploadNotFound
	}
	pending := "uploads/" + unit.String() + "/" + id.String()

	// Phase 1: read metadata without a row lock so blocked storage reads of up
	// to 10 MiB never hold document.upload locked against concurrent transactions.
	meta, err := c.readPending(ctx, tx, target, id, actor, purpose, pending, false)
	if err != nil {
		return empty, err
	}
	data, err := c.verifiedBytes(ctx, pending, purpose, meta.kind, meta.size)
	if err != nil {
		return empty, err
	}
	digest := sha256.Sum256(data)

	// Phase 2: serialize with concurrent claims and cleanup, then recheck owner,
	// unit, purpose, expiry, pending status, and declared metadata under lock.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, uploadLockKey(unit, id)); err != nil {
		return empty, fmt.Errorf("serialize upload claim: %w", err)
	}
	locked, err := c.readPending(ctx, tx, target, id, actor, purpose, pending, true)
	if err != nil {
		return empty, err
	}
	if locked != meta {
		return empty, domain.ErrUploadInvalid
	}

	key := "units/" + unit.String() + "/" + purpose + "/" + id.String()
	attemptID, err := c.recordStaging(ctx, target, unit, id, purpose, key, digest[:])
	if err != nil {
		return empty, err
	}
	if err := c.Objects.Stage(ctx, tx, key, data); err != nil {
		return empty, domain.ErrUploadInvalid
	}
	if err := c.markClaimed(ctx, tx, target, id, actor, attemptID, purpose, pending); err != nil {
		return empty, err
	}
	return domain.StoredFile{Key: key, ContentType: meta.kind, SizeBytes: meta.size}, nil
}

// recordStaging commits the cleanup record independently of tx so a rollback
// after Stage succeeds leaves the abandoned object key tracked for cleanup.
func (c Claims) recordStaging(ctx context.Context, target *value.ID, unit, uploadID value.ID, purpose, key string, digest []byte) (value.ID, error) {
	attemptID := value.NewID()
	var err error
	if target != nil {
		pool := c.Console.Pool
		if pool == nil {
			pool = c.Pool
		}
		if pool == nil {
			return value.ID{}, domain.ErrUploadInvalid
		}
		err = db.InConsoleTx(ctx, pool, func(atx pgx.Tx) error {
			_, execErr := atx.Exec(ctx, `INSERT INTO document.staged_object(id,upload_id,unit_id,purpose,object_key,content_sha256)
 VALUES($1,$2,$3,$4,$5,$6)`, attemptID, uploadID, unit, purpose, key, digest)
			if execErr != nil {
				return fmt.Errorf("insert console staged object: %w", execErr)
			}
			return nil
		})
	} else {
		if c.Pool == nil {
			return value.ID{}, domain.ErrUploadInvalid
		}
		err = pgx.BeginFunc(ctx, c.Pool, func(atx pgx.Tx) error {
			if scopeErr := db.ScopeTx(ctx, atx); scopeErr != nil {
				return fmt.Errorf("scope staged object tx: %w", scopeErr)
			}
			_, execErr := atx.Exec(ctx, `INSERT INTO document.staged_object(id,upload_id,purpose,object_key,content_sha256)
 VALUES($1,$2,$3,$4,$5)`, attemptID, uploadID, purpose, key, digest)
			if execErr != nil {
				return fmt.Errorf("insert staged object: %w", execErr)
			}
			return nil
		})
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("record staging: %w", err)
	}
	return attemptID, nil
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
