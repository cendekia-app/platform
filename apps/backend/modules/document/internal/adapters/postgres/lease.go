package postgres

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"
)

type Leases struct {
	Pool    *pgxpool.Pool
	Clock   value.Clock
	Objects interface {
		Objects
		SignUpload(context.Context, string, string, int32, time.Time) (string, error)
		DownloadURL(context.Context, string) (string, error)
	}
}

func (s Leases) IssueLogo(ctx context.Context, key, kind string, size int32) (domain.Lease, error) {
	var out domain.Lease
	scope, ok := tenancy.From(ctx)
	subject, _ := tenancy.SubjectFrom(ctx)
	actor, err := value.ParseID(subject)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) || tenancy.IsConsole(ctx) || err != nil {
		return out, db.ErrNoUnit
	}
	if s.Objects == nil {
		return out, domain.ErrUploadNotFound
	}
	digest := sha256.Sum256([]byte(key))
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		id := value.NewID()
		pending := "uploads/" + scope.Unit.String() + "/" + id.String()
		_, err := tx.Exec(ctx, `INSERT INTO document.upload(id,purpose,declared_type,declared_size,object_key,created_by,expires_at,retry_digest)
 VALUES($1,'unit_logo',$2,$3,$4,$5,$6,$7) ON CONFLICT (unit_id,created_by,purpose,retry_digest) DO NOTHING`, id, kind, size, pending, actor, s.Clock.Now().Add(10*time.Minute), digest[:])
		if err != nil {
			return fmt.Errorf("create logo upload: %w", err)
		}
		var valid bool
		err = tx.QueryRow(ctx, `SELECT id,object_key,expires_at,status='pending' AND declared_type=$3 AND declared_size=$4
 FROM document.upload WHERE unit_id=tenancy.current_unit() AND created_by=$1 AND purpose='unit_logo' AND retry_digest=$2 FOR UPDATE`, actor, digest[:], kind, size).Scan(&out.ID, &pending, &out.ExpiresAt, &valid)
		if err != nil {
			return fmt.Errorf("read logo upload: %w", err)
		}
		if !valid || !out.ExpiresAt.After(s.Clock.Now()) {
			return domain.ErrRetry
		}
		out.URL, err = s.Objects.SignUpload(ctx, pending, kind, size, out.ExpiresAt)
		if err != nil {
			return fmt.Errorf("sign logo upload: %w", err)
		}
		return nil
	})
	if err != nil {
		return out, fmt.Errorf("commit lease: %w", err)
	}
	return out, nil
}
