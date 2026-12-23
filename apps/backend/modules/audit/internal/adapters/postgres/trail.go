package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

func (r *Reads) Entries(ctx context.Context, f application.Filter) ([]application.Entry, error) {
	var entries []application.Entry
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT id,seq,occurred_at,actor_kind,coalesce(actor_subject,''),coalesce(role,''),source_ip,coalesce(user_agent,''),
 action,target_type,target_id,changes,coalesce(note,''),encode(hash,'hex')
 FROM audit.entry
 WHERE unit_id=(tenancy.readable_units())[1] AND seq < $1
 AND ($2::text='' OR occurred_at >= (nullif($2,'')::date::timestamp AT TIME ZONE 'Asia/Jakarta'))
 AND ($3::text='' OR occurred_at < ((nullif($3,'')::date+1)::timestamp AT TIME ZONE 'Asia/Jakarta'))
 AND ($4::text='' OR actor_subject=$4) AND ($5::text='' OR action=$5)
 AND ($6::text='' OR target_type=$6) AND ($7::uuid IS NULL OR target_id=$7)
 AND ($8::uuid IS NULL OR id=$8) ORDER BY seq DESC LIMIT $9`, f.Before, f.From, f.To, f.Subject, f.Action, f.TargetType, f.Target, f.ID, f.Limit+1).Query(func(rows pgx.Rows) error {
			var err error
			entries, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (application.Entry, error) {
				var e application.Entry
				err := row.Scan(&e.ID, &e.Seq, &e.At, &e.Actor.Kind, &e.Actor.Subject, &e.Actor.Role, &e.Actor.IP, &e.Actor.UserAgent, &e.Action, &e.TargetType, &e.TargetID, &e.Changes, &e.Note, &e.Hash)
				if err != nil {
					return e, fmt.Errorf("entries: %w", err)
				}
				return e, nil
			})
			if err != nil {
				return fmt.Errorf("entries: %w", err)
			}
			return nil
		})
	})
	return entries, err
}

func (r *Reads) Status(ctx context.Context) (application.Status, error) {
	var status application.Status
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT count(*),(SELECT max(day) FROM audit.daily_digest),(SELECT max(verified_at) FROM audit.verification) FROM audit.entry`).QueryRow(func(row pgx.Row) error {
			return row.Scan(&status.Count, &status.Digest, &status.Verified)
		})
		b.Queue(`SELECT id,unit_id,kind,coalesce(seq,0),day,detected_at FROM audit.chain_break WHERE resolved_at IS NULL ORDER BY detected_at DESC,id LIMIT 20`).Query(func(rows pgx.Rows) error {
			var err error
			status.Breaks, err = pgx.CollectRows(rows, pgx.RowToStructByPos[application.Break])
			if err != nil {
				return fmt.Errorf("status: %w", err)
			}
			return nil
		})
	})
	return status, err
}
