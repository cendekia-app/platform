package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type Activations struct {
	Environment string
	Console     db.ConsolePool
	Ownership   org.ConsoleOwnership
	Documents   document.UploadClaimer
	Audit       audit.Service
}

const activationFields = `id,foundation_id,unit_id,activated_on,students_submitted,students_recorded,
 class_groups_submitted,class_groups_recorded,student_completeness,class_group_completeness,
 regional_check_id,deployment_evidence_id,signed_document_upload_id,override_reason,supersedes,supersede_reason,recorded_by`
const activationSelect = "SELECT " + activationFields + ",created_at FROM billing.activation_record "

func scanActivation(row pgx.Row) (domain.ActivationRecord, error) {
	var r domain.ActivationRecord
	var override, reason *string
	err := row.Scan(&r.ID, &r.FoundationID, &r.UnitID, &r.ActivatedOn, &r.StudentsSubmitted, &r.StudentsRecorded,
		&r.ClassGroupsSubmitted, &r.ClassGroupsRecorded, &r.StudentCompleteness, &r.ClassGroupCompleteness,
		&r.RegionalCheckID, &r.DeploymentEvidenceID, &r.SignedDocumentUploadID, &override, &r.Supersedes, &reason, &r.RecordedBy, &r.CreatedAt)
	if err != nil {
		return r, fmt.Errorf("read activation: %w", err)
	}
	if override != nil {
		r.OverrideReason = *override
	}
	if reason != nil {
		r.SupersedeReason = *reason
	}
	return r, nil
}

func (s *Activations) List(ctx context.Context, foundation value.ID, cursor string, limit int) (domain.ActivationRecordPage, error) {
	page := domain.ActivationRecordPage{Items: []domain.ActivationSummary{}}
	var f, ts, id any
	if foundation != (value.ID{}) {
		f = foundation
	}
	if cursor != "" {
		c, err := decodeTimeIDCursor(cursor)
		if err != nil {
			return page, err
		}
		ts, id = c.ts, c.id
	}
	err := inConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, activationSelect+`WHERE ($1::uuid IS NULL OR foundation_id=$1)
 AND ($2::timestamptz IS NULL OR (created_at,id)<($2,$3))
 ORDER BY created_at DESC,id DESC LIMIT $4`, f, ts, id, limit+1)
		if err != nil {
			return fmt.Errorf("list activations: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(page.Items) == limit {
				last := page.Items[limit-1]
				page.NextCursor = encodeTimeIDCursor(last.CreatedAt, last.ID)
				break
			}
			r, err := scanActivation(rows)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, domain.ActivationSummary{ActivationFacts: r.ActivationFacts, UnitID: r.UnitID, ActivatedOn: r.ActivatedOn, SignedDocumentUploadID: r.SignedDocumentUploadID, Supersedes: r.Supersedes})
		}
		return rows.Err()
	})
	return page, err
}

func activationLock(ctx context.Context, tx pgx.Tx, key string) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", key); err != nil {
		return fmt.Errorf("lock activation: %w", err)
	}
	return nil
}

func (s *Activations) Append(ctx context.Context, key string, r domain.ActivationRecord, validate application.ValidateActivation) (domain.ActivationRecord, bool, error) {
	var replayed bool
	err := inConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		var err error
		replayed, err = replayActivation(ctx, tx, key, &r)
		if replayed || err != nil {
			return err
		}
		if s.Ownership == nil || s.Audit == nil {
			return domain.ErrActivationUnavailable
		}
		if err := activationLock(ctx, tx, "activation:unit:"+r.UnitID.String()); err != nil {
			return err
		}
		r.FoundationID, err = s.Ownership.FoundationOf(ctx, r.UnitID)
		if err != nil || r.FoundationID == (value.ID{}) {
			return domain.ErrInvalidActivation
		}
		if _, err := tx.Exec(ctx, "SELECT billing.lock_deployment($1,$2)", r.FoundationID, s.Environment); err != nil {
			return fmt.Errorf("lock deployment: %w", err)
		}
		prior, err := priorUnits(ctx, tx, r)
		if err != nil {
			return err
		}
		// EP-18 serialises regional changes on this same unit key (seed 18).
		// Hold the read lock through audit and commit, including during the guard calls.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock_shared(hashtextextended($1::text,18))", r.UnitID.String()); err != nil {
			return fmt.Errorf("lock regional clearance: %w", err)
		}
		if err := validate(ctx, &r, prior); err != nil {
			return err
		}
		if err := s.claim(ctx, tx, r); err != nil {
			return err
		}
		if err := insertActivation(ctx, tx, key, &r); err != nil {
			return err
		}
		return s.auditRecord(ctx, tx, r)
	})
	return r, replayed, err
}

func replayActivation(ctx context.Context, tx pgx.Tx, key string, r *domain.ActivationRecord) (bool, error) {
	if err := activationLock(ctx, tx, "activation:key:"+r.RecordedBy.String()+":"+key); err != nil {
		return false, err
	}
	old, err := scanActivation(tx.QueryRow(ctx, activationSelect+"WHERE recorded_by=$1 AND request_key=$2", r.RecordedBy, key))
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !sameRequest(old.CreateActivationRecordRequest, r.CreateActivationRecordRequest) {
		return false, domain.ErrActivationKey
	}
	*r = old
	return true, nil
}

func sameRequest(a, b domain.CreateActivationRecordRequest) bool {
	samePrior := a.Supersedes == nil && b.Supersedes == nil ||
		a.Supersedes != nil && b.Supersedes != nil && *a.Supersedes == *b.Supersedes
	return samePrior && a.UnitID == b.UnitID && a.ActivatedOn == b.ActivatedOn &&
		a.SignedDocumentUploadID == b.SignedDocumentUploadID && a.OverrideReason == b.OverrideReason &&
		a.SupersedeReason == b.SupersedeReason
}

func priorUnits(ctx context.Context, tx pgx.Tx, r domain.ActivationRecord) ([]application.PriorUnit, error) {
	var head, foundation value.ID
	var previous value.Date
	err := tx.QueryRow(ctx, `SELECT c.record_id,c.foundation_id,a.activated_on
 FROM billing.activation_current c JOIN billing.activation_record a ON a.id=c.record_id
 WHERE c.unit_id=$1`, r.UnitID).Scan(&head, &foundation, &previous)
	switch {
	case err == nil:
		if foundation != r.FoundationID || r.Supersedes == nil || *r.Supersedes != head {
			return nil, domain.ErrActivationExists
		}
		if err := r.CheckCorrectionDate(previous); err != nil {
			return nil, err
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, fmt.Errorf("activation head: %w", err)
	case r.Supersedes != nil:
		return nil, domain.ErrActivationExists
	}
	// Corrections must re-establish clean-week proof for the new effective date.
	// Only units that went live before this unit's original admission qualify.
	rows, err := tx.Query(ctx, `SELECT c.unit_id,r.activated_on FROM billing.activation_current c
 JOIN billing.activation_record r ON r.id=c.record_id
 JOIN billing.activation_record root ON root.unit_id=c.unit_id AND root.supersedes IS NULL
 LEFT JOIN billing.activation_record own ON own.unit_id=$2 AND own.supersedes IS NULL
 WHERE c.foundation_id=$1 AND c.unit_id<>$2
 AND (own.id IS NULL OR (root.created_at,root.id)<(own.created_at,own.id))`, r.FoundationID, r.UnitID)
	if err != nil {
		return nil, fmt.Errorf("prior units: %w", err)
	}
	prior, err := pgx.CollectRows(rows, pgx.RowToStructByPos[application.PriorUnit])
	if err != nil {
		return nil, fmt.Errorf("read prior units: %w", err)
	}
	return prior, nil
}

func (s *Activations) claim(ctx context.Context, tx pgx.Tx, r domain.ActivationRecord) error {
	var approved bool
	err := tx.QueryRow(ctx, `SELECT decision='approved' AND review_by >= $3 AND NOT EXISTS (
 SELECT FROM billing.deployment_evidence n WHERE n.foundation_id=d.foundation_id AND n.environment=d.environment AND n.version>d.version)
 FROM billing.deployment_evidence d WHERE id=$1 AND foundation_id=$2 AND environment=$4`, r.DeploymentEvidenceID, r.FoundationID, r.ActivatedOn, s.Environment).Scan(&approved)
	if err != nil || !approved {
		return domain.ErrDeployment
	}
	if s.Documents == nil {
		return domain.ErrEvidence
	}
	file, err := s.Documents.ClaimUpload(ctx, tx, &r.UnitID, r.SignedDocumentUploadID, "billing.activation_evidence")
	if err != nil || file.ContentType != "application/pdf" || file.SizeBytes <= 0 || file.SizeBytes > 10<<20 {
		return domain.ErrEvidence
	}
	return nil
}

func insertActivation(ctx context.Context, tx pgx.Tx, key string, r *domain.ActivationRecord) error {
	r.ID = value.NewID()
	err := tx.QueryRow(ctx, `INSERT INTO billing.activation_record (`+activationFields+`,request_key,created_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NULLIF($14,''),$15,NULLIF($16,''),$17,$18,clock_timestamp()) RETURNING created_at`,
		r.ID, r.FoundationID, r.UnitID, r.ActivatedOn, r.StudentsSubmitted, r.StudentsRecorded, r.ClassGroupsSubmitted, r.ClassGroupsRecorded,
		r.StudentCompleteness, r.ClassGroupCompleteness, r.RegionalCheckID, r.DeploymentEvidenceID, r.SignedDocumentUploadID, r.OverrideReason,
		r.Supersedes, r.SupersedeReason, r.RecordedBy, key).Scan(&r.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert activation: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO billing.activation_current (unit_id,foundation_id,record_id) VALUES ($1,$2,$3)
 ON CONFLICT (unit_id) DO UPDATE SET record_id=excluded.record_id`, r.UnitID, r.FoundationID, r.ID)
	if err != nil {
		return fmt.Errorf("advance activation: %w", err)
	}
	return nil
}

func (s *Activations) auditRecord(ctx context.Context, tx pgx.Tx, r domain.ActivationRecord) error {
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("encode activation: %w", err)
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("audit fields: %w", err)
	}
	changes := make([]audit.Change, 0, len(fields))
	for k, v := range fields {
		changes = append(changes, audit.Change{Field: k, New: v})
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Field < changes[j].Field })
	err = s.Audit.Record(ctx, tx, audit.Entry{Action: "billing.activation_record.create", TargetType: "billing.activation_record", TargetID: r.ID, Changes: changes})
	if err != nil {
		return fmt.Errorf("audit activation: %w", err)
	}
	return nil
}
