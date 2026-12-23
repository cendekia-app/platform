package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/domain"
)

const (
	replayWindow = 7 * 24 * time.Hour

	incidentSelect = `SELECT i.id,i.foundation_id,i.unit_ids,i.detected_at,i.severity,i.summary,i.processor_aware_at,
 i.controller_aware_at,i.public_notice_required,i.affected_subject_count,i.status,i.version,
 coalesce((SELECT jsonb_agg(jsonb_build_object('id',n.id,'recipient',n.recipient,'due_at',n.due_at,'status',n.status,
  'sent_at',n.sent_at,'channel',n.channel,'evidence_ref',n.evidence_ref) ORDER BY n.due_at,n.recipient)
  FROM privacy.incident_notice n WHERE n.incident_id=i.id),'[]') FROM privacy.incident i `
)

// Incidents keeps breaches for console staff. Every write and its audit entry share one transaction.
type Incidents struct {
	Pool   *pgxpool.Pool
	Clock  value.Clock
	Target func(ctx context.Context, tx pgx.Tx, foundation value.ID, unit *value.ID) (bool, error)
	Audit  func(ctx context.Context, tx pgx.Tx, action string, id value.ID, before, after map[string]string) error
}

func collect(ctx context.Context, tx pgx.Tx, query string, args ...any) ([]domain.Incident, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("read incidents: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Incident])
	if err != nil {
		return nil, fmt.Errorf("read incidents: %w", err)
	}
	return out, nil
}

func read(ctx context.Context, tx pgx.Tx, id value.ID) (domain.Incident, error) {
	rows, err := collect(ctx, tx, incidentSelect+"WHERE i.id=$1", id)
	if err != nil {
		return domain.Incident{}, err
	}
	if len(rows) == 0 {
		return domain.Incident{}, domain.ErrMissing
	}
	return rows[0], nil
}

// List returns incidents newest detection first, one past limit.
func (s Incidents) List(ctx context.Context, status string, cursor *value.ID, limit int32) ([]domain.Incident, error) {
	var out []domain.Incident
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		if cursor != nil {
			if _, err := read(ctx, tx, *cursor); errors.Is(err, domain.ErrMissing) {
				return domain.ErrCursor
			} else if err != nil {
				return err
			}
		}
		var err error
		out, err = collect(ctx, tx, incidentSelect+`WHERE ($1='' OR i.status=$1)
 AND ($2::uuid IS NULL OR (i.detected_at,i.id)<(SELECT c.detected_at,c.id FROM privacy.incident c WHERE c.id=$2))
 ORDER BY i.detected_at DESC,i.id DESC LIMIT $3`, status, cursor, limit+1)
		return err
	})
	return out, err
}

// Create records an incident with its required notices. A retry under the same key returns the same incident.
func (s Incidents) Create(ctx context.Context, actor value.ID, key string, in domain.Incident) (domain.Incident, bool, error) {
	data, err := json.Marshal(in)
	if err != nil {
		return in, false, fmt.Errorf("encode incident: %w", err)
	}
	digest := sha256.Sum256(data)
	var out domain.Incident
	var replayed bool
	err = db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "privacy.incident:"+actor.String()+":"+key); err != nil {
			return fmt.Errorf("lock submission key: %w", err)
		}
		now := s.Clock.Now()
		if _, err := tx.Exec(ctx, "DELETE FROM privacy.console_idempotency WHERE created_at<=$1", now.Add(-replayWindow)); err != nil {
			return fmt.Errorf("expire submission keys: %w", err)
		}
		var before []byte
		var id value.ID
		err := tx.QueryRow(ctx, "SELECT request_hash,incident_id FROM privacy.console_idempotency WHERE actor=$1 AND key=$2", actor, key).Scan(&before, &id)
		if err == nil {
			if !bytes.Equal(before, digest[:]) {
				return domain.ErrKeyReused
			}
			replayed = true
			out, err = read(ctx, tx, id)
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read submission key: %w", err)
		}
		if out, err = s.insert(ctx, tx, in, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO privacy.console_idempotency(actor,key,request_hash,incident_id,created_at) VALUES($1,$2,$3,$4,$5)", actor, key, digest[:], out.ID, now); err != nil {
			return fmt.Errorf("save submission key: %w", err)
		}
		return nil
	})
	return out, replayed, err
}

func (s Incidents) insert(ctx context.Context, tx pgx.Tx, in domain.Incident, now time.Time) (domain.Incident, error) {
	i, err := in.Report(now)
	if err != nil {
		return i, err
	}
	i.ID = value.NewID()
	for _, unit := range i.UnitIDs {
		ok, err := s.Target(ctx, tx, i.FoundationID, &unit)
		if err != nil {
			return i, err
		}
		if !ok {
			return i, domain.FieldError{Field: "unitIds", Message: "Pilih sekolah dari yayasan ini"}
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO privacy.incident(id,foundation_id,unit_ids,detected_at,severity,summary,processor_aware_at,
 controller_aware_at,public_notice_required,affected_subject_count,status,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		i.ID, i.FoundationID, i.UnitIDs, i.DetectedAt, i.Severity, i.Summary, i.ProcessorAwareAt, i.ControllerAwareAt,
		i.PublicNotice, i.Affected, i.Status, i.Version); err != nil {
		return i, fmt.Errorf("save incident: %w", err)
	}
	if err := addNotices(ctx, tx, i.ID, i.Notices); err != nil {
		return i, err
	}
	if err := s.keep(ctx, tx, i.ID); err != nil {
		return i, err
	}
	if err := s.Audit(ctx, tx, "privacy.incident.create", i.ID, nil, facts(i)); err != nil {
		return i, err
	}
	return read(ctx, tx, i.ID)
}

func addNotices(ctx context.Context, tx pgx.Tx, incident value.ID, notices []domain.Notice) error {
	for _, n := range notices {
		if _, err := tx.Exec(ctx, "INSERT INTO privacy.incident_notice(id,incident_id,recipient,due_at) VALUES($1,$2,$3,$4) ON CONFLICT (incident_id,recipient) DO NOTHING", n.ID, incident, n.Recipient, n.DueAt); err != nil {
			return fmt.Errorf("save incident notice: %w", err)
		}
	}
	return nil
}

// facts are the audited fields. The summary is free text, so the trail keeps only that it changed.
func facts(i domain.Incident) map[string]string {
	at := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.UTC().Format(time.RFC3339)
	}
	out := map[string]string{
		"foundationId": i.FoundationID.String(), "severity": i.Severity, "status": i.Status, "summary": i.Summary,
		"processorAwareAt": at(i.ProcessorAwareAt), "controllerAwareAt": at(i.ControllerAwareAt),
		"publicNoticeRequired": strconv.FormatBool(i.PublicNotice),
	}
	if i.Affected != nil {
		out["affectedSubjectCount"] = strconv.Itoa(int(*i.Affected))
	}
	return out
}

// keep saves the incident's current version, so an edit never replaces what was reported before it.
func (s Incidents) keep(ctx context.Context, tx pgx.Tx, id value.ID) error {
	actor, _ := tenancy.SubjectFrom(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO privacy.incident_version(incident_id,version,recorded_by,recorded_at,snapshot)
 SELECT id,version,$2,$3,to_jsonb(i) FROM privacy.incident i WHERE id=$1`, id, actor, s.Clock.Now()); err != nil {
		return fmt.Errorf("keep incident version: %w", err)
	}
	return nil
}

func (s Incidents) save(ctx context.Context, tx pgx.Tx, before, next domain.Incident) error {
	if _, err := tx.Exec(ctx, `UPDATE privacy.incident SET severity=$2,summary=$3,processor_aware_at=$4,controller_aware_at=$5,
 public_notice_required=$6,affected_subject_count=$7,status=$8,version=$9,closed_at=CASE WHEN $8='closed' THEN $10::timestamptz END WHERE id=$1`, next.ID, next.Severity, next.Summary,
		next.ProcessorAwareAt, next.ControllerAwareAt, next.PublicNotice, next.Affected, next.Status, next.Version, s.Clock.Now()); err != nil {
		return fmt.Errorf("change incident: %w", err)
	}
	if err := addNotices(ctx, tx, next.ID, next.Notices); err != nil {
		return err
	}
	if err := s.keep(ctx, tx, next.ID); err != nil {
		return err
	}
	return s.Audit(ctx, tx, "privacy.incident.update", next.ID, facts(before), facts(next))
}

// hold locks the incident first and reads it after, so the notices it returns are not older than the lock.
func hold(ctx context.Context, tx pgx.Tx, id value.ID) (domain.Incident, error) {
	if _, err := tx.Exec(ctx, "SELECT FROM privacy.incident WHERE id=$1 FOR UPDATE", id); err != nil {
		return domain.Incident{}, fmt.Errorf("lock incident: %w", err)
	}
	return read(ctx, tx, id)
}

// Change edits an incident that is still at version.
func (s Incidents) Change(ctx context.Context, id value.ID, version int32, c domain.Change) (domain.Incident, error) {
	var out domain.Incident
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		before, err := hold(ctx, tx, id)
		if err != nil {
			return err
		}
		if before.Version != version {
			return domain.StaleError{Current: before.Version}
		}
		next, err := before.Apply(c, s.Clock.Now())
		if err != nil {
			return err
		}
		if err := s.save(ctx, tx, before, next); err != nil {
			return err
		}
		out, err = read(ctx, tx, id)
		return err
	})
	return out, err
}

// AddPublic requires a public notice for an incident.
func (s Incidents) AddPublic(ctx context.Context, id value.ID) (domain.Notice, error) {
	var out domain.Notice
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		before, err := hold(ctx, tx, id)
		if err != nil {
			return err
		}
		next, notice, err := before.AddPublic()
		if err != nil {
			return err
		}
		out = notice
		if next.Version == before.Version {
			return nil
		}
		return s.save(ctx, tx, before, next)
	})
	return out, err
}

// Send appends one dispatch and moves its notice. It locks the incident, so a notice cannot change while the incident
// is being closed.
func (s Incidents) Send(ctx context.Context, actor, notice value.ID, d domain.Dispatch) (domain.Notice, error) {
	var out domain.Notice
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		var id value.ID
		err := tx.QueryRow(ctx, "SELECT incident_id FROM privacy.incident_notice WHERE id=$1", notice).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrMissing
		}
		if err != nil {
			return fmt.Errorf("find notice: %w", err)
		}
		incident, err := hold(ctx, tx, id)
		if err != nil {
			return err
		}
		var before domain.Notice
		for _, n := range incident.Notices {
			if n.ID == notice {
				before = n
			}
		}
		now := s.Clock.Now()
		if out, err = before.Dispatched(d, incident.DetectedAt, now); err != nil {
			return err
		}
		delivery := "partial"
		if d.Complete {
			delivery = "complete"
		}
		tag, err := tx.Exec(ctx, `INSERT INTO privacy.incident_notice_attempt(id,notice_id,attempted_at,channel,exposure_categories,
 exposure_timing_and_method,mitigation_and_recovery,evidence_ref,delivery_status,recorded_by,recorded_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT (notice_id,evidence_ref) DO NOTHING`, value.NewID(), notice, d.SentAt, d.Channel,
			d.Exposure, d.How, d.Mitigation, d.Evidence, delivery, actor, now)
		if err != nil {
			return fmt.Errorf("record notice attempt: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.FieldError{Field: "evidenceRef", Message: "Bukti ini sudah dipakai, simpan bukti baru"}
		}
		if _, err := tx.Exec(ctx, "UPDATE privacy.incident_notice SET status=$2,sent_at=$3,channel=$4,evidence_ref=$5 WHERE id=$1", notice, out.Status, out.SentAt, out.Channel, out.Evidence); err != nil {
			return fmt.Errorf("change notice: %w", err)
		}
		return s.Audit(ctx, tx, "privacy.incident_notice.send", notice,
			map[string]string{"status": before.Status}, map[string]string{"status": out.Status, "recipient": out.Recipient, "channel": d.Channel})
	})
	return out, err
}

// Alerts warns once four hours before an unfinished notice is due and once more when it is overdue (FR-028).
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
