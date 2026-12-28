package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	a "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

func (s session) job(ctx context.Context, id value.ID) (a.Record, error) {
	var r a.Record
	var job d.RepairJob
	err := s.tx.QueryRow(ctx, `SELECT snapshot FROM procurement.repair_revision WHERE unit_id=tenancy.current_unit() AND target_id=$1 ORDER BY version DESC LIMIT 1`, id).Scan(&job)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, d.ErrMissing
	}
	r.Job = &job
	r.ProcurementSaved = job.ProcurementSaved
	return r, db.Doing("load repair", err)
}

// Apply custody after selecting the last revision. An earlier assignment never grants access.
func (s session) Jobs(ctx context.Context, cursor, owner *value.ID) ([]d.RepairJob, error) {
	return db.List(ctx, s.tx, "list repairs", `WITH latest AS (
 SELECT DISTINCT ON(target_id) target_id,snapshot,worker_id,reporter_id,priority,due
 FROM procurement.repair_revision WHERE unit_id=`+db.ReadableUnit+` ORDER BY target_id,version DESC
 ), ranked AS (
 SELECT target_id,snapshot,row_number() OVER(ORDER BY priority, due NULLS FIRST, target_id DESC) AS position
 FROM latest WHERE $2::uuid IS NULL OR reporter_id=$2 OR worker_id=$2
 )
 SELECT snapshot FROM ranked WHERE $1::uuid IS NULL OR position>(SELECT position FROM ranked WHERE target_id=$1)
 ORDER BY position LIMIT 51`, []any{cursor, owner}, pgx.RowTo[d.RepairJob])
}

func (s session) Photos(ctx context.Context, id value.ID, owner *value.ID) (d.RepairPhotos, error) {
	var photos d.RepairPhotos
	err := s.tx.QueryRow(ctx, `WITH latest AS (
 SELECT worker_id,reporter_id,unit_id,target_id FROM procurement.repair_revision
 WHERE unit_id=`+db.ReadableUnit+` AND target_id=$1 ORDER BY version DESC LIMIT 1
 )
 SELECT initial.photo, closing.photo FROM latest
 JOIN procurement.repair_revision initial USING(unit_id,target_id)
 LEFT JOIN procurement.repair_revision closing ON closing.unit_id=latest.unit_id AND closing.target_id=latest.target_id AND closing.priority=3
 WHERE initial.version=1 AND ($2::uuid IS NULL OR latest.reporter_id=$2 OR latest.worker_id=$2)`, id, owner).Scan(&photos.Before, &photos.After)
	if errors.Is(err, pgx.ErrNoRows) {
		return photos, d.ErrMissing
	}
	return photos, db.Doing("load repair photos", err)
}

func (s session) appendJob(ctx context.Context, r a.Revision) error {
	j := r.Job
	j.ProcurementSaved = r.ProcurementSaved
	var worker *value.ID
	var due *value.Date
	if x := j.Assignment; x != nil {
		worker = &x.WorkerID
		due = &x.Due
	}
	_, err := s.tx.Run(ctx, "record repair", `INSERT INTO procurement.repair_revision
 (target_id,version,action,account_id,staff_id,request_key,digest,reporter_id,worker_id,priority,due,snapshot,photo,created_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`, r.ID, r.Version, r.Action, r.By.Account, r.By.Staff, r.Key, r.Digest, j.Reporter.ID, worker, j.Priority(), due, j, r.Photo, r.By.At)
	if err != nil {
		return err
	}
	if r.Action != a.AssignRepair && r.Action != a.PlanMaintenance && r.Action != a.CloseRepair {
		return nil
	}
	if s.notices == nil {
		return d.ErrUnavailable
	}
	to := []notify.Recipient{{StaffID: j.Reporter.ID}}
	label := "Petugas perbaikan sudah ditunjuk"
	if j.Planned {
		label = "Perawatan sudah dijadwalkan"
	}
	if j.Closed != nil {
		label = "Pekerjaan sarana sudah selesai"
	} else if *worker != j.Reporter.ID {
		to = append(to, notify.Recipient{StaffID: *worker})
	}
	return db.Doing("enqueue repair notice", s.notices.Enqueue(ctx, s.tx, notify.Message{
		Template: notify.WorkStatus, To: to,
		Params:    map[string]string{"unitName": r.By.UnitName, "link": "/procurement/repairs", "statusLabel": label},
		SourceKey: fmt.Sprintf("repair:%s:%d", r.ID, r.Version),
	}))
}
