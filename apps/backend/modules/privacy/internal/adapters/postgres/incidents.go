package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

const incidentSelect = `SELECT id,foundation_id,unit_ids,detected_at,severity,summary,processor_aware_at,controller_aware_at,
 public_notice_required,affected_subject_count,status,version FROM privacy.incident `
const noticeSelect = `SELECT id,recipient,due_at,status,sent_at,coalesce(channel,''),evidence_ref FROM privacy.incident_notice `

func loadIncident(ctx context.Context, tx pgx.Tx, id value.ID) (r a.Incident, err error) {
	err = tx.QueryRow(ctx, incidentSelect+"WHERE id=$1 FOR UPDATE", id).Scan(&r.ID, &r.FoundationID, &r.UnitIDs, &r.DetectedAt, &r.Severity, &r.Summary, &r.ProcessorAwareAt, &r.ControllerAwareAt, &r.PublicNoticeRequired, &r.AffectedSubjectCount, &r.Status, &r.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		err = a.NotFound
	}
	return r, err
}
func notices(ctx context.Context, tx pgx.Tx, id value.ID) ([]a.Dispatch, error) {
	rows, err := tx.Query(ctx, noticeSelect+"WHERE incident_id=$1 ORDER BY due_at,recipient", id)
	if err != nil {
		return nil, fmt.Errorf("read notices: %w", err)
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[a.Dispatch])
	if err != nil {
		return nil, fmt.Errorf("collect notices: %w", err)
	}
	return list, nil
}
func (s Register) Open(ctx context.Context, key string, in a.Incident) (out a.Incident, err error) {
	if s.Targets == nil {
		return out, a.Unavailable
	}
	actor, _ := tenancy.SubjectFrom(ctx)
	raw, err := json.Marshal(in)
	if err != nil {
		return out, a.Invalid
	}
	sum := sha256.Sum256(raw)
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		if err := lock(ctx, tx, actor+":"+key); err != nil {
			return err
		}
		var id value.ID
		var hash []byte
		err := tx.QueryRow(ctx, "SELECT id,fingerprint FROM privacy.incident WHERE created_by=$1 AND submission_key=$2", actor, key).Scan(&id, &hash)
		if err == nil {
			if !bytes.Equal(hash, sum[:]) {
				return a.Replay
			}
			out, err = loadIncident(ctx, tx, id)
			if err != nil {
				return err
			}
			out.Notices, err = notices(ctx, tx, id)
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		for _, unit := range in.UnitIDs {
			ok, e := s.Targets.CheckTarget(ctx, tx, in.FoundationID, &unit)
			if e != nil {
				return e
			}
			if !ok {
				return a.Foundation
			}
		}
		out = in
		out.ID = value.NewID()
		out.Status = "open"
		out.Version = 1
		_, err = tx.Exec(ctx, `INSERT INTO privacy.incident(id,foundation_id,unit_ids,detected_at,severity,summary,processor_aware_at,
 controller_aware_at,public_notice_required,affected_subject_count,created_by,submission_key,fingerprint)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, out.ID, out.FoundationID, out.UnitIDs, out.DetectedAt, out.Severity, out.Summary, out.ProcessorAwareAt, out.ControllerAwareAt, out.PublicNoticeRequired, out.AffectedSubjectCount, actor, key, sum[:])
		if err != nil {
			return fmt.Errorf("open: %w", err)
		}
		return s.classify(ctx, tx, &out)
	})
	return out, err
}
func (s Register) classify(ctx context.Context, tx pgx.Tx, r *a.Incident) error {
	due, err := r.Required(s.Clock.Now())
	if err != nil {
		return err
	}
	for group, deadline := range due {
		if _, err := tx.Exec(ctx, `INSERT INTO privacy.incident_notice(id,incident_id,recipient,due_at) VALUES($1,$2,$3,$4)
 ON CONFLICT(incident_id,recipient) DO NOTHING`, value.NewID(), r.ID, group, deadline); err != nil {
			return fmt.Errorf("create notice: %w", err)
		}
	}
	r.Notices, err = notices(ctx, tx, r.ID)
	if err != nil {
		return err
	}
	for _, notice := range r.Notices {
		if r.Status == "closed" && notice.Status != "sent" {
			return a.Transition
		}
	}
	actor, _ := tenancy.SubjectFrom(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO privacy.incident_version(incident_id,version,recorded_by,snapshot)
 SELECT id,version,$2,to_jsonb(i)-'fingerprint'-'submission_key' FROM privacy.incident i WHERE id=$1`, r.ID, actor)
	if err != nil {
		return fmt.Errorf("save revision: %w", err)
	}
	return s.record(ctx, tx, "incident.manage", "incident", r.ID)
}
func (s Register) Update(ctx context.Context, id value.ID, version int32, edit a.Edit) (r a.Incident, err error) {
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		var e error
		r, e = loadIncident(ctx, tx, id)
		if e != nil {
			return e
		}
		if version != r.Version {
			return a.Version
		}
		return s.change(ctx, tx, &r, edit)
	})
	return r, err
}
func (s Register) change(ctx context.Context, tx pgx.Tx, r *a.Incident, edit a.Edit) error {
	if err := r.Apply(edit); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE privacy.incident SET severity=$2,summary=$3,processor_aware_at=$4,controller_aware_at=$5,
 public_notice_required=$6,affected_subject_count=$7,status=$8,version=$9,closed_at=CASE WHEN $8='closed' THEN $10::timestamptz END WHERE id=$1`,
		r.ID, r.Severity, r.Summary, r.ProcessorAwareAt, r.ControllerAwareAt, r.PublicNoticeRequired, r.AffectedSubjectCount, r.Status, r.Version, s.Clock.Now())
	if err != nil {
		return fmt.Errorf("revise incident: %w", err)
	}
	return s.classify(ctx, tx, r)
}
func (s Register) PublicNotice(ctx context.Context, id value.ID) (out a.Dispatch, err error) {
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		r, e := loadIncident(ctx, tx, id)
		if e != nil {
			return e
		}
		if r.PublicNoticeRequired {
			r.Notices, e = notices(ctx, tx, id)
		} else {
			yes := true
			e = s.change(ctx, tx, &r, a.Edit{Public: &yes})
		}
		if e != nil {
			return e
		}
		for _, n := range r.Notices {
			if n.Recipient == "public" {
				out = n
				return nil
			}
		}
		return a.Transition
	})
	return out, err
}
func (s Register) Send(ctx context.Context, id value.ID, d a.Attempt) (out a.Dispatch, err error) {
	if !d.Valid(s.Clock.Now()) {
		return out, a.Invalid
	}
	actor, _ := tenancy.SubjectFrom(ctx)
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		var inc value.ID
		var status, recipient string
		var aware time.Time
		e := tx.QueryRow(ctx, `SELECT n.incident_id,n.status,n.recipient,CASE WHEN n.recipient='foundation' THEN i.processor_aware_at ELSE i.controller_aware_at END
 FROM privacy.incident_notice n JOIN privacy.incident i ON i.id=n.incident_id WHERE n.id=$1 FOR UPDATE OF n,i`, id).Scan(&inc, &status, &recipient, &aware)
		if errors.Is(e, pgx.ErrNoRows) {
			return a.NotFound
		}
		if e != nil {
			return fmt.Errorf("send: %w", e)
		}
		if status == "sent" {
			return a.Sent
		}
		if d.SentAt.Before(aware) || (recipient == "public") != (d.Channel == "public_notice") {
			return a.Invalid
		}
		tag, e := tx.Exec(ctx, `INSERT INTO privacy.incident_notice_attempt(id,notice_id,attempted_at,channel,exposure_categories,
 exposure_timing_and_method,mitigation_and_recovery,evidence_ref,delivery_status,recorded_by)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,CASE WHEN $9 THEN 'complete' ELSE 'partial' END,$10) ON CONFLICT DO NOTHING`, value.NewID(), id, d.SentAt, d.Channel, d.ExposureCategories, d.ExposureTimingAndMethod, d.MitigationAndRecovery, d.EvidenceRef, d.Complete, actor)
		if e != nil {
			return fmt.Errorf("send: %w", e)
		}
		if tag.RowsAffected() == 0 {
			return a.Replay
		}
		e = tx.QueryRow(ctx, `UPDATE privacy.incident_notice SET channel=$2,sent_at=CASE WHEN $3 THEN $4::timestamptz END,
 status=CASE WHEN $3 THEN 'sent' ELSE 'partial' END,evidence_ref=$5 WHERE id=$1
 RETURNING id,recipient,due_at,status,sent_at,channel,evidence_ref`, id, d.Channel, d.Complete, d.SentAt, d.EvidenceRef).Scan(&out.ID, &out.Recipient, &out.DueAt, &out.Status, &out.SentAt, &out.Channel, &out.EvidenceRef)
		if e != nil {
			return fmt.Errorf("send: %w", e)
		}
		return s.record(ctx, tx, "incident.manage", "incident_notice", id)
	})
	return out, err
}
func (s Register) Incidents(ctx context.Context, q a.Search) (out []a.Incident, err error) {
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		rows, e := tx.Query(ctx, incidentSelect+"WHERE ($1='' OR status=$1) ORDER BY detected_at DESC,id LIMIT $2 OFFSET $3", q.Status, q.Limit+1, q.Offset)
		if e != nil {
			return fmt.Errorf("incidents: %w", e)
		}
		out, e = pgx.CollectRows(rows, func(row pgx.CollectableRow) (r a.Incident, err error) {
			err = row.Scan(&r.ID, &r.FoundationID, &r.UnitIDs, &r.DetectedAt, &r.Severity, &r.Summary, &r.ProcessorAwareAt, &r.ControllerAwareAt, &r.PublicNoticeRequired, &r.AffectedSubjectCount, &r.Status, &r.Version)
			if err != nil {
				return r, fmt.Errorf("incidents: %w", err)
			}
			return r, nil
		})
		if e != nil {
			return fmt.Errorf("incidents: %w", e)
		}
		for i := range out {
			out[i].Notices, e = notices(ctx, tx, out[i].ID)
			if e != nil {
				return e
			}
		}
		return nil
	})
	return out, err
}
func Alerts(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, at time.Time) error {
	// Log before commit. A crash may repeat a warning but cannot silence it.
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE privacy.incident_notice SET
 warned_at=coalesce(warned_at,$1),overdue_at=CASE WHEN due_at<=$1 THEN $1 ELSE overdue_at END
 WHERE status<>'sent' AND due_at<=$1::timestamptz+interval '4 hours'
 AND (warned_at IS NULL OR (due_at<=$1 AND overdue_at IS NULL)) RETURNING id,recipient,due_at`, at)
		if err != nil {
			return fmt.Errorf("claim notice alerts: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id value.ID
			var recipient string
			var due time.Time
			if err := rows.Scan(&id, &recipient, &due); err != nil {
				return fmt.Errorf("notice alert: %w", err)
			}
			log.ErrorContext(ctx, "privacy-notice-due", "severity", "CRITICAL", "notice_id", id, "recipient_group", recipient, "overdue", !due.After(at))
		}
		return rows.Err()
	})
	if err != nil {
		return fmt.Errorf("alerts: %w", err)
	}
	return nil
}
