package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type ClientReports struct {
	Console db.ConsolePool
	Audit   audit.Service
}

const reportSelect = `SELECT id,foundation_id,month,availability,backup_days_succeeded,restore_drill_outcome,coalesce(notes,''),figures,sent_at,coalesce(sent_channel,''),created_by,created_at,version FROM billing.client_report `

func scanReport(row pgx.Row) (application.ClientReport, error) {
	var r application.ClientReport
	err := row.Scan(&r.ID, &r.FoundationID, &r.Month, &r.Availability, &r.BackupDaysSucceeded, &r.RestoreDrillOutcome, &r.Notes, &r.Figures, &r.SentAt, &r.SentChannel, &r.CreatedBy, &r.CreatedAt, &r.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, domain.ErrReportMissing
	}
	return r, db.Doing("read monthly report", err)
}

func (s *ClientReports) audit(ctx context.Context, tx pgx.Tx, action string, target value.ID, note string, fields map[string]any) error {
	if s.Audit == nil {
		return domain.ErrReportUnavailable
	}
	entry := audit.Entry{Action: "billing.client_report." + action, TargetType: "billing.client_report", TargetID: target, Note: note}
	for k, v := range fields {
		data, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("encode report change: %w", err)
		}
		entry.Changes = append(entry.Changes, audit.Change{Field: k, New: data})
	}
	return db.Doing("audit monthly report", s.Audit.Record(ctx, tx, entry))
}

func (s *ClientReports) List(ctx context.Context, foundation value.ID, cursor string, limit int) (application.ClientReportPage, error) {
	page := application.ClientReportPage{Items: []application.ClientReport{}}
	var ts, id any
	if cursor != "" {
		c, err := decodeTimeIDCursor(cursor)
		if err != nil {
			return page, err
		}
		ts, id = c.ts, c.id
	}
	err := inConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, reportSelect+`WHERE foundation_id=$1 AND ($2::timestamptz IS NULL OR (created_at,id)<($2,$3)) ORDER BY created_at DESC,id DESC LIMIT $4`, foundation, ts, id, limit+1)
		if err != nil {
			return fmt.Errorf("list monthly reports: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(page.Items) == limit {
				last := page.Items[limit-1]
				page.NextCursor = encodeTimeIDCursor(last.CreatedAt, last.ID)
				break
			}
			r, err := scanReport(rows)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("collect reports: %w", err)
		}
		return s.audit(ctx, tx, "read", foundation, "listClientReports", nil)
	})
	return page, err
}

func (s *ClientReports) Get(ctx context.Context, foundation, id value.ID, pdf bool) (application.ClientReport, error) {
	var r application.ClientReport
	err := inConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		var err error
		r, err = scanReport(tx.QueryRow(ctx, reportSelect+"WHERE foundation_id=$1 AND id=$2", foundation, id))
		if err != nil {
			return err
		}
		note := "getClientReport"
		if pdf {
			note += " PDF"
		}
		return s.audit(ctx, tx, "read", id, note, nil)
	})
	return r, err
}

func (s *ClientReports) Replay(ctx context.Context, actor value.ID, key string, in domain.CreateClientReportRequest) (application.ClientReport, bool, error) {
	var r application.ClientReport
	err := inConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		var err error
		r, err = scanReport(tx.QueryRow(ctx, reportSelect+"WHERE created_by=$1 AND request_key=$2", actor, key))
		if errors.Is(err, domain.ErrReportMissing) {
			return nil
		}
		if err != nil {
			return err
		}
		if r.CreateClientReportRequest != in {
			return domain.ErrActivationKey
		}
		r.SentAt, r.SentChannel, r.Version = nil, "", 1
		return s.audit(ctx, tx, "read", r.ID, "createClientReport replay", nil)
	})
	return r, r.ID != (value.ID{}), err
}

func (s *ClientReports) Create(ctx context.Context, key string, r application.ClientReport, start, end value.Date) (application.ClientReport, bool, error) {
	err := inConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		if err := freezeService(ctx, tx, &r, start, end); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO billing.client_report(id,foundation_id,month,availability,backup_days_succeeded,restore_drill_outcome,notes,figures,created_by,created_at,request_key)
 VALUES($1,$2,$3,$4,$5,$6,nullif($7,''),$8,$9,$10,$11) ON CONFLICT DO NOTHING`, r.ID, r.FoundationID, r.Month, r.Availability, r.BackupDaysSucceeded, r.RestoreDrillOutcome, r.Notes, r.Figures, r.CreatedBy, r.CreatedAt, key)
		if err != nil {
			return fmt.Errorf("insert monthly report: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrReportExists
		}
		return s.audit(ctx, tx, "create", r.ID, "", map[string]any{"foundationId": r.FoundationID, "month": r.Month, "availability": r.Availability, "backupDaysSucceeded": r.BackupDaysSucceeded, "restoreDrillOutcome": r.RestoreDrillOutcome, "version": r.Version})
	})
	if errors.Is(err, domain.ErrReportExists) {
		old, ok, e := s.Replay(ctx, r.CreatedBy, key, r.CreateClientReportRequest)
		if e != nil || ok {
			return old, ok, e
		}
	}
	return r, false, err
}

func freezeService(ctx context.Context, tx pgx.Tx, r *application.ClientReport, start, end value.Date) error {
	err := tx.QueryRow(ctx, `SELECT count(*),percentile_disc(0.5) WITHIN GROUP(ORDER BY first_response_working_minutes)
 FROM billing.support_ticket WHERE foundation_id=$1 AND received_at >= $2::date::timestamp AT TIME ZONE 'Asia/Jakarta'
 AND received_at < $3::date::timestamp AT TIME ZONE 'Asia/Jakarta'`, r.FoundationID, start, end).Scan(&r.Figures.SupportContacts, &r.Figures.MedianFirstResponseWorkingMinutes)
	if err != nil {
		return fmt.Errorf("freeze support figures: %w", err)
	}
	// Activation holds importer counts approved for console use. Never open a tenant scope here.
	rows, err := tx.Query(ctx, `SELECT DISTINCT ON (unit_id) unit_id,student_completeness,class_group_completeness
 FROM billing.activation_record WHERE foundation_id=$1 AND activated_on<$2
 ORDER BY unit_id,activated_on DESC,created_at DESC,id DESC LIMIT $3`, r.FoundationID, end, application.MaxReportUnits+1)
	if err != nil {
		return fmt.Errorf("freeze activation counts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var c application.ReportCompleteness
		if err := rows.Scan(&c.UnitID, &c.StudentCompleteness, &c.ClassGroupCompleteness); err != nil {
			return fmt.Errorf("read completeness: %w", err)
		}
		if len(r.Figures.Completeness) == application.MaxReportUnits {
			return domain.ErrReportLimit
		}
		r.Figures.Completeness = append(r.Figures.Completeness, c)
	}
	return db.Doing("collect completeness", rows.Err())
}

func (s *ClientReports) Send(ctx context.Context, foundation, id value.ID, version int32, in domain.RecordClientReportSentRequest, now time.Time) (application.ClientReport, error) {
	var r application.ClientReport
	err := inConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		var err error
		r, err = scanReport(tx.QueryRow(ctx, reportSelect+"WHERE foundation_id=$1 AND id=$2 FOR UPDATE", foundation, id))
		if err != nil {
			return err
		}
		if err := r.CheckDelivery(version, in, now); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `UPDATE billing.client_report SET sent_at=$2,sent_channel=$3,version=version+1 WHERE id=$1 AND foundation_id=$4 RETURNING sent_at,sent_channel,version`, id, in.SentAt, in.SentChannel, foundation).Scan(&r.SentAt, &r.SentChannel, &r.Version)
		if err != nil {
			return fmt.Errorf("record monthly delivery: %w", err)
		}
		return s.audit(ctx, tx, "update", id, "", map[string]any{"sentAt": r.SentAt, "sentChannel": r.SentChannel, "version": r.Version})
	})
	return r, err
}
