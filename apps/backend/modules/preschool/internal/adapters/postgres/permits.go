package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

const permits = `SELECT id,student_id,guardian_id,name,relationship,first_day,last_day,given_via,created_at,withdrawn_at IS NOT NULL
 FROM preschool.collector_permit WHERE unit_id=` + scopedUnit

func (s session) Permits(ctx context.Context, student value.ID, from value.Date) ([]d.Permit, error) {
	return db.List(ctx, s.tx, "read permits", permits+` AND student_id=$1 AND last_day>=$2 AND withdrawn_at IS NULL ORDER BY created_at DESC,id`,
		[]any{student, from}, pgx.RowToStructByPos[d.Permit])
}

func (s session) Permit(ctx context.Context, id value.ID) (d.Permit, error) {
	return one(db.List(ctx, s.tx, "read permit", permits+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Permit]))
}

func (s session) PermitByKey(ctx context.Context, student value.ID, key string) (d.Permit, error) {
	return one(db.List(ctx, s.tx, "read permit of a key", permits+` AND student_id=$1 AND submission_key=$2`, []any{student, key}, pgx.RowToStructByPos[d.Permit]))
}

func (s session) AddPermit(ctx context.Context, p d.Permit, by value.ID, key string) error {
	_, err := s.tx.Run(ctx, "add permit", `INSERT INTO preschool.collector_permit(id,unit_id,student_id,guardian_id,name,relationship,first_day,last_day,given_via,submission_key,created_by,created_at)
 VALUES($1,`+scopedUnit+`,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, p.ID, p.Student, p.Guardian, p.Name, p.Relationship, p.First, p.Last, p.Via, key, by, p.CreatedAt)
	return err
}

func (s session) WithdrawPermit(ctx context.Context, id, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "withdraw permit", `UPDATE preschool.collector_permit SET withdrawn_by=$2,withdrawn_at=$3 WHERE unit_id=`+scopedUnit+` AND id=$1 AND withdrawn_at IS NULL`, id, by, at)
	if err == nil && n == 0 {
		return d.ErrNotFound
	}
	return err
}
