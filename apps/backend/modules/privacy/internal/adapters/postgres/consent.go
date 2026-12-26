// Package postgres persists privacy decisions under the caller's tenant scope.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

type Consent struct {
	Pool      *pgxpool.Pool
	Audit     audit.Service
	Documents document.UploadClaimer
}

func (c Consent) Latest(ctx context.Context, student, guardian value.ID, purpose string) (value.ID, error) {
	var id value.ID
	err := db.InTenantBatch(ctx, c.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT d.authority_id,d.decision FROM consent_decision d JOIN consent_purpose p ON d.purpose_id=p.id
 WHERE d.student_id=$1 AND d.guardian_id=$2 AND p.code=$3 AND p.active
 ORDER BY d.decided_on DESC,d.recorded_at DESC,d.id DESC LIMIT 1`, student, guardian, purpose).QueryRow(func(row pgx.Row) error {
			var decision string
			err := row.Scan(&id, &decision)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if decision != "given" {
				id = value.ID{}
			}
			if err != nil {
				return fmt.Errorf("latest: %w", err)
			}
			return nil
		})
	})
	return id, err
}

func (c Consent) Append(ctx context.Context, d application.Decision, key string, controller, processor value.ID) (application.Decision, error) {
	actor, ok := tenancy.ActorFrom(ctx)
	if !ok || c.Audit == nil {
		return application.Decision{}, application.Unavailable
	}
	err := pgx.BeginFunc(ctx, c.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, d.PurposeID.String()); err != nil {
			return fmt.Errorf("append: %w", err)
		}
		var existing application.Decision
		err := tx.QueryRow(ctx, `SELECT id,student_id,guardian_id,authority_id,purpose_id,decision,notice_id,evidence,upload_id,decided_on,recorded_at
 FROM consent_decision WHERE recorded_by=$1 AND submission_key=$2`, actor.Subject, key).Scan(&existing.ID, &existing.StudentID, &existing.GuardianID, &existing.AuthorityID, &existing.PurposeID, &existing.Decision, &existing.NoticeID, &existing.Evidence, &existing.UploadID, &existing.DecidedOn, &existing.RecordedAt)
		if err == nil {
			if !sameDecision(d, existing) {
				return application.Replay
			}
			d = existing
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("append: %w", err)
		}
		if err := validate(ctx, tx, d); err != nil {
			return err
		}
		if d.Evidence == "signed_form" {
			if c.Documents == nil || d.UploadID == nil {
				return application.Evidence
			}
			if _, err := c.Documents.ClaimUpload(ctx, tx, nil, *d.UploadID, "privacy.consent_form"); err != nil {
				return application.Evidence
			}
		}
		err = tx.QueryRow(ctx, `INSERT INTO consent_decision(id,student_id,guardian_id,authority_id,purpose_id,decision,notice_id,evidence,upload_id,decided_on,controller_ref,processor_ref,recorded_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) RETURNING recorded_at`, d.ID, d.StudentID, d.GuardianID, d.AuthorityID, d.PurposeID, d.Decision, d.NoticeID, d.Evidence, d.UploadID, d.DecidedOn, controller, processor, actor.Subject, key).Scan(&d.RecordedAt)
		if err != nil {
			return fmt.Errorf("append: %w", err)
		}
		return c.Audit.Record(ctx, tx, audit.Entry{Action: "privacy.consent.record", TargetType: "privacy.consent_decision", TargetID: d.ID, Changes: []audit.Change{{Field: "decision", Secret: true}}})
	})
	if err != nil {
		return application.Decision{}, fmt.Errorf("record consent: %w", err)
	}
	return d, nil
}

func validate(ctx context.Context, tx pgx.Tx, d application.Decision) error {
	if d.Decision == "withdrawn" {
		return allowed(tx.QueryRow(ctx, `SELECT decision='given' AND authority_id=$4 AND notice_id=$5 AND decided_on<=$6 FROM consent_decision
 WHERE student_id=$1 AND guardian_id=$2 AND purpose_id=$3 ORDER BY decided_on DESC,recorded_at DESC,id DESC LIMIT 1`, d.StudentID, d.GuardianID, d.PurposeID, d.AuthorityID, d.NoticeID, d.DecidedOn), application.Authority)
	}
	if err := allowed(tx.QueryRow(ctx, `SELECT active FROM consent_purpose WHERE id=$1`, d.PurposeID), application.Inactive); err != nil {
		return err
	}
	return allowed(tx.QueryRow(ctx, `SELECT id=$1 FROM notice WHERE effective_from<=$2 ORDER BY effective_from DESC,version DESC LIMIT 1`, d.NoticeID, d.DecidedOn), application.WrongNotice)
}

// allowed answers refusal when the row is missing or says no. A query that failed keeps its own error.
func allowed(row pgx.Row, refusal error) error {
	var ok bool
	if err := row.Scan(&ok); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("check consent: %w", err)
	}
	if !ok {
		return refusal
	}
	return nil
}

func sameUpload(a, b *value.ID) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }

func (c Consent) ConsentRoles(ctx context.Context, f value.ID, on value.Date) (controller, processor value.ID, err error) {
	err = db.InTenantBatch(ctx, c.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT controller_ref,processor_ref FROM consent_roles WHERE foundation_id=$1 AND effective_from<=$2
 AND (effective_until IS NULL OR effective_until>=$2)`, f, on).Query(func(rows pgx.Rows) error {
			pair, e := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[struct{ Controller, Processor value.ID }])
			controller, processor = pair.Controller, pair.Processor
			if e != nil {
				return fmt.Errorf("consent roles: %w", e)
			}
			return nil
		})
	})
	return controller, processor, err
}

func sameDecision(d, existing application.Decision) bool {
	return d.StudentID == existing.StudentID && d.GuardianID == existing.GuardianID && d.PurposeID == existing.PurposeID && d.NoticeID == existing.NoticeID && d.AuthorityID == existing.AuthorityID && d.Decision == existing.Decision && d.DecidedOn == existing.DecidedOn && d.Evidence == existing.Evidence && sameUpload(d.UploadID, existing.UploadID)
}
