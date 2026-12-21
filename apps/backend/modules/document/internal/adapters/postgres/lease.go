package postgres

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type Leases struct {
	Console    db.ConsolePool
	Units      org.ConsoleUnits
	Access     access.Service
	Authorizer authz.Authorizer
	Pool       *pgxpool.Pool
	Clock      value.Clock
	Objects    interface {
		Objects
		SignUpload(context.Context, string, string, int32, time.Time) (string, error)
		DownloadURL(context.Context, string) (string, error)
	}
}

func (s Leases) Issue(ctx context.Context, target *value.ID, key, purpose, kind string, size int32) (domain.Lease, error) {
	var out domain.Lease
	unit, actor, err := s.authorize(ctx, target, purpose, kind, size)
	if err != nil {
		return out, err
	}
	digest := sha256.Sum256([]byte(key))
	create := func(tx pgx.Tx) error {
		if target != nil {
			exists, err := s.Units.UnitExists(ctx, tx, unit)
			if err != nil {
				return err
			}
			if !exists {
				return authz.ErrForbidden
			}
		} else if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		id := value.NewID()
		pending := "uploads/" + unit.String() + "/" + id.String()
		_, err := tx.Exec(ctx, `INSERT INTO document.upload(id,purpose,declared_type,declared_size,object_key,created_by,expires_at,retry_digest,unit_id)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,coalesce($9::uuid,tenancy.current_unit())) ON CONFLICT (unit_id,created_by,purpose,retry_digest) DO NOTHING`, id, purpose, kind, size, pending, actor, s.Clock.Now().Add(10*time.Minute), digest[:], target)
		if err != nil {
			return fmt.Errorf("create pending upload: %w", err)
		}
		var valid bool
		err = tx.QueryRow(ctx, `SELECT id,object_key,expires_at,status='pending' AND declared_type=$3 AND declared_size=$4
 FROM document.upload WHERE unit_id=coalesce($5::uuid,tenancy.current_unit()) AND created_by=$1 AND purpose=$6 AND retry_digest=$2 FOR UPDATE`, actor, digest[:], kind, size, target, purpose).Scan(&out.ID, &pending, &out.ExpiresAt, &valid)
		if err != nil {
			return fmt.Errorf("read upload: %w", err)
		}
		if !valid || !out.ExpiresAt.After(s.Clock.Now()) {
			return domain.ErrRetry
		}
		out.URL, err = s.Objects.SignUpload(ctx, pending, kind, size, out.ExpiresAt)
		if err != nil {
			return fmt.Errorf("sign upload: %w", err)
		}
		return nil
	}
	if target == nil {
		err = pgx.BeginFunc(ctx, s.Pool, create)
	} else {
		err = db.InConsoleTx(ctx, s.Console.Pool, create)
	}
	if err != nil {
		return out, fmt.Errorf("commit lease: %w", err)
	}
	return out, nil
}

func (s Leases) authorize(ctx context.Context, target *value.ID, purpose, kind string, size int32) (value.ID, value.ID, error) {
	var out value.ID
	if target == nil && s.Access == nil {
		return out, out, db.ErrNoUnit
	}
	if target != nil && (s.Authorizer == nil || s.Units == nil) {
		return out, out, db.ErrNoConsole
	}
	unit, actor, err := owner(ctx, target, purpose)
	if err != nil {
		return out, out, authz.ErrForbidden
	}
	p := domain.Purposes[purpose]
	if target != nil {
		if err := s.Authorizer.Authorize(ctx, p.Permission); err != nil {
			return out, out, err
		}
	} else {
		if err := s.Access.Can(ctx, p.Permission, access.Target{}); err != nil {
			return out, out, err
		}
	}
	if reason := p.Check(kind, int64(size)); reason != "" {
		return out, out, domain.Invalid{Reason: reason}
	}
	if s.Objects == nil {
		return out, out, domain.ErrUploadNotFound
	}
	return unit, actor, nil
}
