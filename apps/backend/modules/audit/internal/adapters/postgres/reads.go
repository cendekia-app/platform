package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

type Reads struct{ pool *pgxpool.Pool }

func NewReads(pool *pgxpool.Pool) *Reads { return &Reads{pool: pool} }

func (r *Reads) List(ctx context.Context, f application.ReadFilter) ([]application.ReadEntry, error) {
	var at, id any
	if f.Before != nil {
		at, id = f.Before.At, f.Before.ID
	}
	var entries []application.ReadEntry
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT id,occurred_at,actor_kind,coalesce(actor_subject,''),coalesce(role,''),source_ip,
 operation,purpose,target_type,target_ids,target_count,support_grant_id FROM audit.read_entry
 WHERE unit_id=(tenancy.readable_units())[1] AND ($1::text='' OR occurred_at >= (nullif($1,'')::date::timestamp AT TIME ZONE 'Asia/Jakarta'))
 AND ($2::text='' OR occurred_at < ((nullif($2,'')::date + 1)::timestamp AT TIME ZONE 'Asia/Jakarta'))
 AND ($3::text='' OR actor_subject=$3) AND ($4::uuid IS NULL OR $4=ANY(target_ids))
 AND ($5::timestamptz IS NULL OR occurred_at<$5 OR (occurred_at=$5 AND id>$6))
 ORDER BY occurred_at DESC,id LIMIT $7`, f.From, f.To, f.Subject, f.Target, at, id, f.Limit+1).Query(func(rows pgx.Rows) error {
			var err error
			entries, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (application.ReadEntry, error) {
				var e application.ReadEntry
				err := row.Scan(&e.ID, &e.At, &e.Actor.Kind, &e.Actor.Subject, &e.Actor.Role, &e.Actor.IP, &e.Operation, &e.Purpose, &e.TargetType, &e.TargetIDs, &e.TargetCount, &e.SupportGrantID)
				if err != nil {
					return e, fmt.Errorf("list: %w", err)
				}
				return e, nil
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			return nil
		})
	})
	return entries, err
}
