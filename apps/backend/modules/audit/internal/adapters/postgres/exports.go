package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

type Files interface {
	PutTrail(context.Context, string, io.Reader, int64) error
	DownloadURL(context.Context, string) (string, error)
}
type Exports struct {
	Pool  *pgxpool.Pool
	Files Files
	Audit func(context.Context, pgx.Tx, value.ID) error
}

// Ready is nil without file storage, which leaves exports unavailable.
func (s Exports) Ready() a.Exports {
	if s.Files == nil {
		return nil
	}
	return s
}

const exportRequested = "audit.export_requested"

func (s Exports) Queue(ctx context.Context, key string, x a.Export) (out a.Export, err error) {
	subject, ok := tenancy.SubjectFrom(ctx)
	scope, _ := tenancy.From(ctx)
	if !ok || scope.Support != "" || s.Files == nil {
		return out, errors.New("export unavailable")
	}
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		var ip any
		if src := server.ClientIP(ctx); src.IsValid() {
			ip = src.Unmap().String()
		}
		id := value.NewID()
		err := tx.QueryRow(ctx, `INSERT INTO audit.trail_export(id,requester,request_key,first_day,last_day,action,actor,source_ip,cutoff)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,coalesce((SELECT max(seq) FROM audit.entry WHERE unit_id=tenancy.current_unit()),0))
 ON CONFLICT(unit_id,requester,request_key) DO NOTHING RETURNING id,created_at`, id, subject, key, x.From, x.To, x.Action, x.Subject, ip).Scan(&out.ID, &out.Created)
		if errors.Is(err, pgx.ErrNoRows) {
			var same bool
			err = tx.QueryRow(ctx, `SELECT id,created_at,completed_at IS NOT NULL,(first_day,last_day,action,actor)=($3::date,$4::date,$5::text,$6::text) FROM audit.trail_export WHERE requester=$1 AND request_key=$2`, subject, key, x.From, x.To, x.Action, x.Subject).Scan(&out.ID, &out.Created, &out.Done, &same)
			if err != nil {
				return fmt.Errorf("check replay: %w", err)
			}
			if !same {
				return a.ErrExportKey
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("queue export: %w", err)
		}
		if err := s.Audit(ctx, tx, id); err != nil {
			return err
		}
		e, err := event.New(exportRequested, scope.Unit, out.Created, id)
		if err != nil {
			return err
		}
		return event.Publish(ctx, tx, "audit", e)
	})
	if err == nil && out.Done {
		return s.Lookup(ctx, out.ID)
	}
	if err != nil {
		return out, fmt.Errorf("queue: %w", err)
	}
	return out, nil
}

func object(unit, id value.ID) string {
	return "units/" + unit.String() + "/audit.export/" + id.String()
}

func (s Exports) Lookup(ctx context.Context, id value.ID) (x a.Export, err error) {
	subject, ok := tenancy.SubjectFrom(ctx)
	scope, _ := tenancy.From(ctx)
	if !ok || scope.Support != "" || s.Files == nil {
		return x, errors.New("export unavailable")
	}
	err = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT id,created_at,completed_at IS NOT NULL FROM audit.trail_export WHERE id=$1 AND requester=$2`, id, subject).QueryRow(func(r pgx.Row) error { return r.Scan(&x.ID, &x.Created, &x.Done) })
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return x, a.ErrUnknownExport
	}
	if err == nil && x.Done {
		x.URL, err = s.Files.DownloadURL(ctx, object(scope.Unit, id))
	}
	return x, err
}

func (s Exports) Subscribe(bus event.Bus) error {
	return bus.Subscribe(exportRequested, "audit.export", func(ctx context.Context, e event.Event) error {
		var id value.ID
		scope, ok := tenancy.From(ctx)
		if !ok || scope.Unit != e.UnitID || scope.Unit == (value.ID{}) || json.Unmarshal(e.Payload, &id) != nil {
			return event.Poison(errors.New("invalid audit export"))
		}
		if s.Files == nil {
			return errors.New("audit exports disabled")
		}
		return event.Once(ctx, s.Pool, "audit.export", e, func(ctx context.Context, tx pgx.Tx) error {
			return s.build(ctx, tx, e.UnitID, id)
		})
	})
}

// COPY serializes the already redacted, immutable entries. A pinned upper sequence
// keeps the size pass and streamed upload identical. No plaintext temporary files.
const csvSQL = `COPY (SELECT e.id,e.seq,e.occurred_at,e.actor_kind,
 audit.csv_cell(e.actor_subject) AS actor_subject,audit.csv_cell(e.role) AS role,e.source_ip,
 audit.csv_cell(e.user_agent) AS user_agent,audit.csv_cell(e.action) AS action,
 audit.csv_cell(e.target_type) AS target_type,e.target_id,e.changes,audit.csv_cell(e.note) AS note,encode(e.hash,'hex') AS hash
 FROM audit.entry e JOIN audit.trail_export x ON e.unit_id=x.unit_id
 WHERE x.id=current_setting('app.audit_export')::uuid AND e.seq<=x.cutoff
 AND e.occurred_at>=x.first_day::timestamp AT TIME ZONE 'Asia/Jakarta'
 AND e.occurred_at<(x.last_day+1)::timestamp AT TIME ZONE 'Asia/Jakarta'
 AND (x.actor='' OR e.actor_subject=x.actor) AND (x.action='' OR e.action=x.action)
 ORDER BY e.seq DESC) TO STDOUT WITH (FORMAT csv,HEADER)`

type byteCount int64

func (n *byteCount) Write(b []byte) (int, error) { *n += byteCount(len(b)); return len(b), nil }

func (s Exports) build(ctx context.Context, tx pgx.Tx, unit, id value.ID) error {
	var done bool
	err := tx.QueryRow(ctx, "SELECT completed_at IS NOT NULL FROM audit.trail_export WHERE id=$1 FOR UPDATE", id).Scan(&done)
	if err != nil {
		return fmt.Errorf("claim export: %w", err)
	}
	if done {
		return nil
	}
	if _, err = tx.Exec(ctx, "SELECT set_config('app.audit_export',$1,true)", id.String()); err != nil {
		return fmt.Errorf("select export: %w", err)
	}
	conn := tx.Conn().PgConn()
	var size byteCount
	rows, err := conn.CopyTo(ctx, &size, csvSQL)
	if err != nil {
		return fmt.Errorf("measure CSV: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit.read_entry(id,actor_kind,actor_subject,role,source_ip,operation,purpose,target_type,target_count)
 SELECT $1,'staff',requester,'principal',source_ip,'createAuditExport','export','audit.entry',$2 FROM audit.trail_export WHERE id=$3`, value.NewID(), rows.RowsAffected(), id)
	if err != nil {
		return fmt.Errorf("record export read: %w", err)
	}
	reader, writer := io.Pipe()
	sent := make(chan error, 1)
	go func() {
		err := s.Files.PutTrail(ctx, object(unit, id), reader, int64(size))
		_ = reader.CloseWithError(err)
		sent <- err
	}()
	_, err = conn.CopyTo(ctx, writer, csvSQL)
	_ = writer.CloseWithError(err)
	if sendErr := <-sent; sendErr != nil {
		return fmt.Errorf("save export: %w", sendErr)
	}
	if err != nil {
		return fmt.Errorf("stream CSV: %w", err)
	}
	if _, err := tx.Exec(ctx, "UPDATE audit.trail_export SET completed_at=now() WHERE id=$1", id); err != nil {
		return fmt.Errorf("complete export: %w", err)
	}
	return nil
}
