package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

const gateRecords = `SELECT id,student_id,class_group_id,day,kind,recorded_at,staff_id,guardian_id,permit_id,coalesce(collector_name,''),coalesce(relationship,''),
 identity_checked,voided_at IS NOT NULL,coalesce(void_reason,'') FROM preschool.gate_record WHERE unit_id=tenancy.current_unit()`

func scanGateRecord(row pgx.CollectableRow) (d.GateRecord, error) {
	var r d.GateRecord
	err := row.Scan(&r.ID, &r.Student, &r.Class, &r.Day, &r.Kind, &r.At, &r.Staff, &r.Collector.Guardian, &r.Collector.Permit, &r.Collector.Name, &r.Collector.Relationship,
		&r.IdentityChecked, &r.Voided, &r.VoidReason)
	return r, db.Doing("scan gate record", err)
}

func (s session) GateDay(ctx context.Context, students []value.ID, day value.Date) ([]d.GateRecord, error) {
	return db.List(ctx, s.tx, "read gate day", gateRecords+` AND student_id=ANY($1::uuid[]) AND day=$2 ORDER BY recorded_at,id`, []any{students, day}, scanGateRecord)
}

func (s session) GateRecord(ctx context.Context, id value.ID) (d.GateRecord, error) {
	return one(db.List(ctx, s.tx, "read gate record", gateRecords+` AND id=$1`, []any{id}, scanGateRecord))
}

func (s session) PickupByKey(ctx context.Context, student value.ID, key string) (d.GateRecord, error) {
	return one(db.List(ctx, s.tx, "read pickup of a key", gateRecords+` AND student_id=$1 AND kind='pickup' AND submission_key=$2`, []any{student, key}, scanGateRecord))
}

func (s session) AddGateRecord(ctx context.Context, r d.GateRecord, by value.ID, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "add gate record", `INSERT INTO preschool.gate_record(id,student_id,class_group_id,day,kind,recorded_at,recorded_by,staff_id,guardian_id,permit_id,collector_name,relationship,identity_checked,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,nullif($11,''),nullif($12,''),$13,nullif($14,'')) ON CONFLICT (unit_id,student_id,day,kind) WHERE voided_at IS NULL DO NOTHING`,
		r.ID, r.Student, r.Class, r.Day, r.Kind, r.At, by, r.Staff, r.Collector.Guardian, r.Collector.Permit, r.Collector.Name, r.Collector.Relationship, r.IdentityChecked, key)
	return n > 0, err
}

func (s session) VoidGateRecord(ctx context.Context, r d.GateRecord, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "void gate record", `UPDATE preschool.gate_record SET voided_at=$2,voided_by=$3,void_reason=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND voided_at IS NULL`, r.ID, at, by, r.VoidReason)
	if err == nil && n == 0 {
		return d.ErrRecordDone
	}
	return err
}
